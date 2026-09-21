package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/iosif/ms-backend/internal/domain"
)

func TestCacheEvitaLlamadasRepetidas(t *testing.T) {
	fuente := &fuenteFalsa{}
	repos := Envolver(fuente)
	ctx := context.Background()
	fecha := time.Date(2026, 9, 11, 0, 0, 0, 0, time.UTC)

	for i := 0; i < 3; i++ {
		if _, err := repos.ObtenerEquiposLiga(ctx, domain.LigaAL, 2026); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerPartidosPorFecha(ctx, 2026, fecha); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerPartidosLiga(ctx, domain.LigaAL, 2026); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerGameLogEquipo(ctx, 141, 2026); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerSalidasPitcher(ctx, 900, 2026); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerTemporadasCarrera(ctx, 900); err != nil {
			t.Fatal(err)
		}
		if _, err := repos.ObtenerSituacionPlayoffs(ctx, domain.LigaAL, 2026, fecha); err != nil {
			t.Fatal(err)
		}
	}

	if fuente.llamadasEquipos != 1 {
		t.Errorf("llamadas a equipos = %d, want 1", fuente.llamadasEquipos)
	}
	if fuente.llamadasPartidos != 1 {
		t.Errorf("llamadas a partidos = %d, want 1", fuente.llamadasPartidos)
	}
	if fuente.llamadasPartidosLiga != 1 {
		t.Errorf("llamadas a partidos de liga = %d, want 1", fuente.llamadasPartidosLiga)
	}
	if fuente.llamadasGameLog != 1 {
		t.Errorf("llamadas a gameLog = %d, want 1", fuente.llamadasGameLog)
	}
	if fuente.llamadasSalidas != 1 {
		t.Errorf("llamadas a salidas = %d, want 1", fuente.llamadasSalidas)
	}
	if fuente.llamadasTemporadas != 1 {
		t.Errorf("llamadas a temporadas = %d, want 1", fuente.llamadasTemporadas)
	}
	if fuente.llamadasPlayoffs != 1 {
		t.Errorf("llamadas a playoffs = %d, want 1", fuente.llamadasPlayoffs)
	}
}

func TestCacheDistingueArgumentos(t *testing.T) {
	fuente := &fuenteFalsa{}
	repos := Envolver(fuente)
	ctx := context.Background()

	if _, err := repos.ObtenerSalidasPitcher(ctx, 900, 2026); err != nil {
		t.Fatal(err)
	}
	if _, err := repos.ObtenerSalidasPitcher(ctx, 901, 2026); err != nil {
		t.Fatal(err)
	}
	if _, err := repos.ObtenerSalidasPitcher(ctx, 900, 2025); err != nil {
		t.Fatal(err)
	}

	if fuente.llamadasSalidas != 3 {
		t.Errorf("llamadas a salidas = %d, want 3 (claves distintas)", fuente.llamadasSalidas)
	}
}

func TestCacheExpira(t *testing.T) {
	c := Nueva()
	llamadas := 0
	calcular := func() (int, error) {
		llamadas++
		return llamadas, nil
	}

	if _, err := recordar(c, "clave", time.Millisecond, calcular); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, err := recordar(c, "clave", time.Millisecond, calcular); err != nil {
		t.Fatal(err)
	}

	if llamadas != 2 {
		t.Errorf("llamadas = %d, want 2 (la entrada debe expirar)", llamadas)
	}
}

func TestCacheNoGuardaErrores(t *testing.T) {
	c := Nueva()
	llamadas := 0
	calcular := func() (int, error) {
		llamadas++
		return 0, context.DeadlineExceeded
	}

	for i := 0; i < 2; i++ {
		if _, err := recordar(c, "clave", time.Hour, calcular); err == nil {
			t.Fatal("esperaba error")
		}
	}

	if llamadas != 2 {
		t.Errorf("llamadas = %d, want 2 (los errores no se cachean)", llamadas)
	}
}

// fuenteLenta se queda esperando hasta que el test la libera, para que varias
// llamadas coincidan en el mismo cálculo.
type fuenteLenta struct {
	fuenteFalsa
	listo chan struct{}
}

func (f *fuenteLenta) ObtenerEquiposLiga(ctx context.Context, liga domain.Liga, temporada int) ([]domain.Equipo, error) {
	<-f.listo
	f.mu.Lock()
	f.llamadasEquipos++
	f.mu.Unlock()
	return []domain.Equipo{{ID: 141}}, nil
}

func TestVueloUnico(t *testing.T) {
	fuente := &fuenteLenta{listo: make(chan struct{})}
	repos := Envolver(fuente)

	const llamadas = 8
	var wg sync.WaitGroup
	for i := 0; i < llamadas; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := repos.ObtenerEquiposLiga(context.Background(), domain.LigaAL, 2026); err != nil {
				t.Errorf("error inesperado: %v", err)
			}
		}()
	}

	// Se deja tiempo a que todas las llamadas lleguen y esperen el mismo vuelo.
	time.Sleep(50 * time.Millisecond)
	close(fuente.listo)
	wg.Wait()

	fuente.mu.Lock()
	got := fuente.llamadasEquipos
	fuente.mu.Unlock()

	if got != 1 {
		t.Errorf("llamadas al origen = %d, want 1 (vuelo único)", got)
	}
}

func TestTTLDeFecha(t *testing.T) {
	hoy := time.Now()
	if got := ttlDeFecha(hoy); got != ttlPartidosHoy {
		t.Errorf("ttl de hoy = %v, want %v", got, ttlPartidosHoy)
	}

	ayer := hoy.AddDate(0, 0, -1)
	if got := ttlDeFecha(ayer); got != ttlPartidosPasado {
		t.Errorf("ttl de ayer = %v, want %v", got, ttlPartidosPasado)
	}
}

func TestTemporadaCerrada(t *testing.T) {
	actual := time.Now().Year()
	if esTemporadaCerrada(actual) {
		t.Errorf("la temporada %d no está cerrada", actual)
	}
	if !esTemporadaCerrada(actual - 1) {
		t.Errorf("la temporada %d debería estar cerrada", actual-1)
	}
}
