package mlbapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
	"github.com/iosif/ms-backend/internal/usecase"
)

const (
	// BaseURL es la base de la MLB Stats API.
	BaseURL = "https://statsapi.mlb.com/api/v1"

	sportMLB   = "1"
	leagueIDAL = 103
	leagueIDNL = 104

	gameTypeRegularSeason = "R"

	defaultTimeout    = 10 * time.Second
	defaultMaxRetries = 2
	defaultBackoff    = 500 * time.Millisecond
)

var (
	_ usecase.EquipoRepository       = (*Client)(nil)
	_ usecase.PartidoRepository      = (*Client)(nil)
	_ usecase.StatsEquipoRepository  = (*Client)(nil)
	_ usecase.StatsPitcherRepository = (*Client)(nil)
)

// Client consulta la MLB Stats API e implementa los puertos definidos por los casos de uso.
type Client struct {
	baseURL    string
	httpClient *http.Client
	maxRetries int
	backoff    time.Duration
}

// NewClient crea un cliente apuntando a baseURL.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
		backoff:    defaultBackoff,
	}
}

// ObtenerEquiposLiga devuelve los equipos de una liga en una temporada.
func (c *Client) ObtenerEquiposLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Equipo, error) {
	body, err := c.get(ctx, "/teams", url.Values{
		"sportId": {sportMLB},
		"season":  {strconv.Itoa(temporada)},
	})
	if err != nil {
		return nil, err
	}
	return MapEquipos(body, liga)
}

// ObtenerSituacionPlayoffs devuelve la situación de cada equipo de la liga en la
// carrera por los playoffs a la fecha indicada.
func (c *Client) ObtenerSituacionPlayoffs(
	ctx context.Context,
	liga domain.Liga,
	temporada int,
	fecha time.Time,
) (map[int]domain.EstadoAcceso, error) {
	body, err := c.get(ctx, "/standings", url.Values{
		"leagueId": {strconv.Itoa(leagueIDDeLiga(liga))},
		"season":   {strconv.Itoa(temporada)},
		"date":     {fecha.Format(formatoFecha)},
	})
	if err != nil {
		return nil, err
	}
	return MapSituacionPlayoffs(body)
}

// ObtenerPartidosPorFecha devuelve los partidos de una fecha.
func (c *Client) ObtenerPartidosPorFecha(ctx context.Context, temporada int, fecha time.Time) ([]domain.Partido, error) {
	body, err := c.get(ctx, "/schedule", url.Values{
		"sportId":  {sportMLB},
		"season":   {strconv.Itoa(temporada)},
		"date":     {fecha.Format(formatoFecha)},
		"gameType": {gameTypeRegularSeason},
		"hydrate":  {"probablePitcher,linescore,team"},
	})
	if err != nil {
		return nil, err
	}
	return MapPartidos(body)
}

// ObtenerPartidosLiga devuelve todos los partidos de la temporada regular de una
// liga. Una sola petición sustituye a las quince que exigía consultar equipo por
// equipo; el caso de uso reparte después los partidos por equipo.
func (c *Client) ObtenerPartidosLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Partido, error) {
	body, err := c.get(ctx, "/schedule", url.Values{
		"sportId":  {sportMLB},
		"leagueId": {strconv.Itoa(leagueIDDeLiga(liga))},
		"season":   {strconv.Itoa(temporada)},
		"gameType": {gameTypeRegularSeason},
	})
	if err != nil {
		return nil, err
	}
	return MapPartidos(body)
}

// ObtenerGameLogEquipo devuelve el log de partidos de bateo de un equipo.
func (c *Client) ObtenerGameLogEquipo(ctx context.Context, equipoID, temporada int) ([]domain.ResultadoEquipo, error) {
	body, err := c.get(ctx, fmt.Sprintf("/teams/%d/stats", equipoID), url.Values{
		"stats":  {"gameLog"},
		"group":  {"hitting"},
		"season": {strconv.Itoa(temporada)},
	})
	if err != nil {
		return nil, err
	}
	return MapGameLogEquipo(body, equipoID)
}

// ObtenerSalidasPitcher devuelve el log de salidas de un lanzador en una temporada.
func (c *Client) ObtenerSalidasPitcher(ctx context.Context, pitcherID, temporada int) ([]domain.SalidaPitcher, error) {
	body, err := c.get(ctx, fmt.Sprintf("/people/%d/stats", pitcherID), url.Values{
		"stats":  {"gameLog"},
		"group":  {"pitching"},
		"season": {strconv.Itoa(temporada)},
	})
	if err != nil {
		return nil, err
	}
	return MapSalidasPitcher(body, pitcherID)
}

// ObtenerTemporadasCarrera devuelve las temporadas en las que el lanzador ha jugado.
func (c *Client) ObtenerTemporadasCarrera(ctx context.Context, pitcherID int) ([]int, error) {
	body, err := c.get(ctx, fmt.Sprintf("/people/%d/stats", pitcherID), url.Values{
		"stats": {"yearByYear"},
		"group": {"pitching"},
	})
	if err != nil {
		return nil, err
	}
	return mapTemporadasCarrera(body)
}

// get realiza una petición GET con reintentos y backoff sobre errores recuperables.
func (c *Client) get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	var ultimoErr error
	for intento := 0; intento <= c.maxRetries; intento++ {
		if intento > 0 {
			if err := c.esperar(ctx, intento); err != nil {
				return nil, err
			}
		}
		body, recuperable, err := c.doGet(ctx, endpoint)
		if err == nil {
			return body, nil
		}
		ultimoErr = err
		if !recuperable {
			return nil, err
		}
	}
	return nil, fmt.Errorf("tras %d intentos: %w", c.maxRetries+1, ultimoErr)
}

func (c *Client) doGet(ctx context.Context, endpoint string) ([]byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= http.StatusInternalServerError {
		return nil, true, fmt.Errorf("la API respondió %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("la API respondió %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return body, false, nil
}

func (c *Client) esperar(ctx context.Context, intento int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(c.backoff * time.Duration(intento)):
		return nil
	}
}
