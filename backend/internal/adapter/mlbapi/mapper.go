package mlbapi

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

const formatoFecha = "2006-01-02"

// --- MapEquipos ---

type teamsResponse struct {
	Teams []struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		Abbreviation string `json:"abbreviation"`
		League       struct {
			ID int `json:"id"`
		} `json:"league"`
		Division struct {
			ID int `json:"id"`
		} `json:"division"`
	} `json:"teams"`
}

// MapEquipos transforma la respuesta de /teams en equipos del dominio,
// filtrando por liga.
func MapEquipos(data []byte, liga domain.Liga) ([]domain.Equipo, error) {
	var resp teamsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando equipos: %w", err)
	}
	idLiga := leagueIDDeLiga(liga)
	var equipos []domain.Equipo
	for _, t := range resp.Teams {
		if t.League.ID != idLiga {
			continue
		}
		equipos = append(equipos, domain.Equipo{
			ID:          t.ID,
			Nombre:      t.Name,
			Abreviatura: t.Abbreviation,
			Liga:        liga,
			Division:    divisionDeID(t.Division.ID),
			Color:       ColorEquipo(t.ID),
			LogoURL:     URLLogoEquipo(t.ID),
		})
	}
	return equipos, nil
}

// --- MapPartidos ---

type probablePitcher struct {
	ID       int    `json:"id"`
	FullName string `json:"fullName"`
}

type gameTeam struct {
	Team struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		Abbreviation string `json:"abbreviation"`
		League       struct {
			ID int `json:"id"`
		} `json:"league"`
		Division struct {
			ID int `json:"id"`
		} `json:"division"`
	} `json:"team"`
	Score           int              `json:"score"`
	ProbablePitcher *probablePitcher `json:"probablePitcher"`
}

type scheduleResponse struct {
	Dates []struct {
		Games []struct {
			GamePk       int    `json:"gamePk"`
			GameDate     string `json:"gameDate"`
			OfficialDate string `json:"officialDate"`
			Status       struct {
				AbstractGameState string `json:"abstractGameState"`
				DetailedState     string `json:"detailedState"`
			} `json:"status"`
			Teams struct {
				Away gameTeam `json:"away"`
				Home gameTeam `json:"home"`
			} `json:"teams"`
			Linescore linescore `json:"linescore"`
		} `json:"games"`
	} `json:"dates"`
}

// linescore trae el estado en vivo del partido, incluidas las bases ocupadas.
type linescore struct {
	Balls         int          `json:"balls"`
	Strikes       int          `json:"strikes"`
	Outs          int          `json:"outs"`
	CurrentInning int          `json:"currentInning"`
	InningState   string       `json:"inningState"`
	Offense       bloqueEquipo `json:"offense"`
	Defense       bloqueEquipo `json:"defense"`
	Teams         struct {
		Home lineasEquipo `json:"home"`
		Away lineasEquipo `json:"away"`
	} `json:"teams"`
}

// bloqueEquipo describe a un equipo en el campo. En offense es el equipo que batea;
// en defense, el que está a la defensa. El pitcher de cada bloque pertenece a ese
// equipo: offense.pitcher es el pitcher del equipo que batea y defense.pitcher el
// que ocupa el montículo.
type bloqueEquipo struct {
	First   *corredor `json:"first"`
	Second  *corredor `json:"second"`
	Third   *corredor `json:"third"`
	Batter  *persona  `json:"batter"`
	Pitcher *persona  `json:"pitcher"`
	Team    struct {
		ID int `json:"id"`
	} `json:"team"`
}

// lineasEquipo son las columnas del marcador para un equipo.
type lineasEquipo struct {
	Runs   int `json:"runs"`
	Hits   int `json:"hits"`
	Errors int `json:"errors"`
}

type corredor struct {
	ID int `json:"id"`
}

type persona struct {
	ID       int    `json:"id"`
	FullName string `json:"fullName"`
}

// MapPartidos transforma la respuesta de /schedule en partidos del dominio.
func MapPartidos(data []byte) ([]domain.Partido, error) {
	var resp scheduleResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando partidos: %w", err)
	}
	var partidos []domain.Partido
	for _, dia := range resp.Dates {
		for _, g := range dia.Games {
			fecha, err := fechaDePartido(g.OfficialDate, g.GameDate)
			if err != nil {
				return nil, err
			}
			partidos = append(partidos, domain.Partido{
				ID:                g.GamePk,
				Fecha:             fecha,
				Inicio:            horaDeInicio(g.GameDate),
				Local:             equipoDeGameTeam(g.Teams.Home),
				Visitante:         equipoDeGameTeam(g.Teams.Away),
				Estado:            estadoDePartido(g.Status.AbstractGameState, g.Status.DetailedState),
				CarrerasLocal:     g.Teams.Home.Score,
				CarrerasVisitante: g.Teams.Away.Score,
				HitsLocal:         g.Linescore.Teams.Home.Hits,
				HitsVisitante:     g.Linescore.Teams.Away.Hits,
				ErroresLocal:      g.Linescore.Teams.Home.Errors,
				ErroresVisitante:  g.Linescore.Teams.Away.Errors,
				PitcherLocal:      pitcherDeProbable(g.Teams.Home.ProbablePitcher),
				PitcherVisitante:  pitcherDeProbable(g.Teams.Away.ProbablePitcher),
				EnVivo:            estadoEnVivo(g.Status.AbstractGameState, g.Linescore, g.Teams.Home.Team.ID),
			})
		}
	}
	return sinPartidosRepetidos(partidos), nil
}

// sinPartidosRepetidos se queda con una sola versión de cada partido. La MLB lista a
// veces la misma fecha dos veces —la original y la de reposición— bajo el mismo
// identificador; se conserva la que se jugó, para no contarla dos veces. El orden de
// los partidos se mantiene.
func sinPartidosRepetidos(partidos []domain.Partido) []domain.Partido {
	posiciones := make(map[int]int, len(partidos))
	unicos := make([]domain.Partido, 0, len(partidos))
	for _, partido := range partidos {
		posicion, repetido := posiciones[partido.ID]
		if !repetido {
			posiciones[partido.ID] = len(unicos)
			unicos = append(unicos, partido)
			continue
		}
		if unicos[posicion].Estado != domain.EstadoFinal && partido.Estado == domain.EstadoFinal {
			unicos[posicion] = partido
		}
	}
	return unicos
}

func fechaDePartido(oficial, completa string) (time.Time, error) {
	if oficial != "" {
		fecha, err := time.Parse(formatoFecha, oficial)
		if err == nil {
			return fecha, nil
		}
	}
	if len(completa) >= len(formatoFecha) {
		fecha, err := time.Parse(formatoFecha, completa[:len(formatoFecha)])
		if err == nil {
			return fecha, nil
		}
	}
	return time.Time{}, fmt.Errorf("fecha de partido inválida: %q / %q", oficial, completa)
}

// horaDeInicio interpreta la marca de tiempo del partido; si no es válida, devuelve cero.
func horaDeInicio(marca string) time.Time {
	inicio, err := time.Parse(time.RFC3339, marca)
	if err != nil {
		return time.Time{}
	}
	return inicio
}

func equipoDeGameTeam(t gameTeam) domain.Equipo {
	return domain.Equipo{
		ID:          t.Team.ID,
		Nombre:      t.Team.Name,
		Abreviatura: t.Team.Abbreviation,
		Liga:        ligaDeID(t.Team.League.ID),
		Division:    divisionDeID(t.Team.Division.ID),
		Color:       ColorEquipo(t.Team.ID),
		LogoURL:     URLLogoEquipo(t.Team.ID),
	}
}

func pitcherDeProbable(p *probablePitcher) *domain.Pitcher {
	if p == nil {
		return nil
	}
	return &domain.Pitcher{
		ID:     p.ID,
		Nombre: p.FullName,
		Foto:   URLFotoPitcher(p.ID),
	}
}

func estadoDePartido(abstract, detailed string) domain.EstadoPartido {
	switch detailed {
	case "Postponed":
		return domain.EstadoPospuesto
	case "Suspended":
		return domain.EstadoSuspendido
	}
	switch abstract {
	case "Final":
		return domain.EstadoFinal
	case "Live":
		return domain.EstadoEnProgreso
	default:
		return domain.EstadoProgramado
	}
}

// estadoEnVivo construye el estado en vivo de un partido en curso. Devuelve nil
// cuando el partido no está en juego: ni las bases ni el conteo tienen sentido
// antes de empezar o una vez terminado.
func estadoEnVivo(abstractGameState string, ls linescore, localID int) *domain.EstadoEnVivo {
	if abstractGameState != "Live" {
		return nil
	}

	// Cada bloque trae el pitcher de su propio equipo; basta con ver en qué bloque
	// aparece el equipo local para asignar cada uno a su lado.
	deBateador := pitcherEnVivo(ls.Offense.Pitcher)
	deDefensor := pitcherEnVivo(ls.Defense.Pitcher)
	pitcherLocal, pitcherVisitante := deBateador, deDefensor
	if ls.Defense.Team.ID == localID {
		pitcherLocal, pitcherVisitante = deDefensor, deBateador
	}

	return &domain.EstadoEnVivo{
		Bases: domain.Bases{
			Primera: ls.Offense.First != nil,
			Segunda: ls.Offense.Second != nil,
			Tercera: ls.Offense.Third != nil,
		},
		Balls:            ls.Balls,
		Strikes:          ls.Strikes,
		Outs:             ls.Outs,
		Inning:           ls.CurrentInning,
		Alta:             ls.InningState == "Top",
		Bateador:         nombreDe(ls.Offense.Batter),
		Lanzador:         nombreDe(ls.Defense.Pitcher),
		BateLocal:        ls.Offense.Team.ID == localID,
		PitcherLocal:     pitcherLocal,
		PitcherVisitante: pitcherVisitante,
	}
}

func pitcherEnVivo(p *persona) *domain.Pitcher {
	if p == nil || p.ID == 0 {
		return nil
	}
	return &domain.Pitcher{
		ID:     p.ID,
		Nombre: p.FullName,
		Foto:   URLFotoPitcher(p.ID),
	}
}

func nombreDe(p *persona) string {
	if p == nil {
		return ""
	}
	return p.FullName
}

// --- MapSituacionPlayoffs ---

// standingsResponse trae solo lo necesario para saber la situación de cada equipo
// en la carrera por los playoffs.
type standingsResponse struct {
	Records []struct {
		TeamRecords []struct {
			Team struct {
				ID int `json:"id"`
			} `json:"team"`
			DivisionChamp             bool   `json:"divisionChamp"`
			Clinched                  bool   `json:"clinched"`
			WildCardEliminationNumber string `json:"wildCardEliminationNumber"`
		} `json:"teamRecords"`
	} `json:"records"`
}

// MapSituacionPlayoffs deduce la situación de cada equipo a partir de la
// clasificación oficial. Devuelve un mapa de identificador de equipo a letra de
// acceso; los equipos sin situación decidida no aparecen.
func MapSituacionPlayoffs(data []byte) (map[int]domain.EstadoAcceso, error) {
	var resp standingsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando clasificación: %w", err)
	}

	situaciones := map[int]domain.EstadoAcceso{}
	for _, record := range resp.Records {
		for _, t := range record.TeamRecords {
			eliminado := t.WildCardEliminationNumber == "E"
			situacion := domain.SituacionPlayoffs(t.DivisionChamp, t.Clinched, eliminado)
			if situacion != "" {
				situaciones[t.Team.ID] = situacion
			}
		}
	}
	return situaciones, nil
}

// --- MapGameLogEquipo ---

type gameLogResponse struct {
	Stats []struct {
		Splits []struct {
			Date   string `json:"date"`
			IsHome bool   `json:"isHome"`
			IsWin  bool   `json:"isWin"`
			Stat   struct {
				Runs        int `json:"runs"`
				Hits        int `json:"hits"`
				BaseOnBalls int `json:"baseOnBalls"`
				HitByPitch  int `json:"hitByPitch"`
				AtBats      int `json:"atBats"`
				TotalBases  int `json:"totalBases"`
				SacFlies    int `json:"sacFlies"`
			} `json:"stat"`
		} `json:"splits"`
	} `json:"stats"`
}

// MapGameLogEquipo transforma el gameLog de bateo de un equipo en resultados del dominio.
func MapGameLogEquipo(data []byte, equipoID int) ([]domain.ResultadoEquipo, error) {
	var resp gameLogResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando gameLog de equipo: %w", err)
	}
	var resultados []domain.ResultadoEquipo
	for _, grupo := range resp.Stats {
		for _, s := range grupo.Splits {
			fecha, err := time.Parse(formatoFecha, s.Date)
			if err != nil {
				return nil, fmt.Errorf("fecha de gameLog inválida %q: %w", s.Date, err)
			}
			resultados = append(resultados, domain.ResultadoEquipo{
				EquipoID: equipoID,
				Fecha:    fecha,
				Ganado:   s.IsWin,
				Carreras: s.Stat.Runs,
				Hits:     s.Stat.Hits,
				BB:       s.Stat.BaseOnBalls,
				HBP:      s.Stat.HitByPitch,
				AB:       s.Stat.AtBats,
				TB:       s.Stat.TotalBases,
				SF:       s.Stat.SacFlies,
				EsLocal:  s.IsHome,
			})
		}
	}
	return resultados, nil
}

// --- MapSalidasPitcher ---

type pitcherGameLogResponse struct {
	Stats []struct {
		Splits []struct {
			Date     string `json:"date"`
			Opponent struct {
				ID int `json:"id"`
			} `json:"opponent"`
			Stat struct {
				InningsPitched string `json:"inningsPitched"`
				EarnedRuns     int    `json:"earnedRuns"`
				BaseOnBalls    int    `json:"baseOnBalls"`
				Hits           int    `json:"hits"`
				Wins           int    `json:"wins"`
				Losses         int    `json:"losses"`
			} `json:"stat"`
		} `json:"splits"`
	} `json:"stats"`
}

// MapSalidasPitcher transforma el gameLog de pitcheo en salidas del dominio.
func MapSalidasPitcher(data []byte, pitcherID int) ([]domain.SalidaPitcher, error) {
	var resp pitcherGameLogResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando salidas de pitcher: %w", err)
	}
	var salidas []domain.SalidaPitcher
	for _, grupo := range resp.Stats {
		for _, s := range grupo.Splits {
			ip, err := parseInningsPitched(s.Stat.InningsPitched)
			if err != nil {
				return nil, err
			}
			fecha, err := time.Parse(formatoFecha, s.Date)
			if err != nil {
				return nil, fmt.Errorf("fecha de salida inválida %q: %w", s.Date, err)
			}
			salidas = append(salidas, domain.SalidaPitcher{
				PitcherID: pitcherID,
				RivalID:   s.Opponent.ID,
				Fecha:     fecha,
				Ganado:    s.Stat.Wins > 0,
				Perdido:   s.Stat.Losses > 0,
				ER:        s.Stat.EarnedRuns,
				BB:        s.Stat.BaseOnBalls,
				H:         s.Stat.Hits,
				IP:        ip,
			})
		}
	}
	return salidas, nil
}

// --- Temporadas de carrera ---

type yearByYearResponse struct {
	Stats []struct {
		Splits []struct {
			Season string `json:"season"`
		} `json:"splits"`
	} `json:"stats"`
}

func mapTemporadasCarrera(data []byte) ([]int, error) {
	var resp yearByYearResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("mapeando temporadas de carrera: %w", err)
	}
	vistas := map[int]bool{}
	var temporadas []int
	for _, grupo := range resp.Stats {
		for _, s := range grupo.Splits {
			t, err := strconv.Atoi(s.Season)
			if err != nil {
				return nil, fmt.Errorf("temporada inválida %q: %w", s.Season, err)
			}
			if !vistas[t] {
				vistas[t] = true
				temporadas = append(temporadas, t)
			}
		}
	}
	return temporadas, nil
}

// parseInningsPitched convierte la notación de béisbol a entradas decimales.
// "4.2" significa 4 entradas y 2 outs, es decir 4⅔ = 4.667.
func parseInningsPitched(valor string) (float64, error) {
	if valor == "" {
		return 0, nil
	}
	partes := strings.SplitN(valor, ".", 2)
	entradas, err := strconv.Atoi(partes[0])
	if err != nil {
		return 0, fmt.Errorf("inningsPitched inválido %q: %w", valor, err)
	}
	if len(partes) == 1 {
		return float64(entradas), nil
	}
	outs, err := strconv.Atoi(partes[1])
	if err != nil {
		return 0, fmt.Errorf("inningsPitched inválido %q: %w", valor, err)
	}
	return float64(entradas) + float64(outs)/3, nil
}

func leagueIDDeLiga(liga domain.Liga) int {
	if liga == domain.LigaNL {
		return leagueIDNL
	}
	return leagueIDAL
}

func divisionDeID(id int) domain.Division {
	switch id {
	case 201, 204:
		return domain.DivisionEste
	case 202, 205:
		return domain.DivisionCentral
	case 200, 203:
		return domain.DivisionOeste
	default:
		return ""
	}
}

func ligaDeID(id int) domain.Liga {
	switch id {
	case leagueIDAL:
		return domain.LigaAL
	case leagueIDNL:
		return domain.LigaNL
	default:
		return ""
	}
}
