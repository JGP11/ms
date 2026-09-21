package mlbapi

import (
	"strings"
	"testing"
)

func TestColorEquipo(t *testing.T) {
	t.Run("C1: equipo conocido devuelve su color", func(t *testing.T) {
		got := ColorEquipo(147)
		if got == colorEquipoPorDefecto {
			t.Errorf("el color de Yankees (147) no debería ser el por defecto")
		}
		if !strings.HasPrefix(got, "#") {
			t.Errorf("el color debería ser hexadecimal, got %q", got)
		}
	})
	t.Run("C2: equipo desconocido devuelve color por defecto", func(t *testing.T) {
		if got := ColorEquipo(9999); got != colorEquipoPorDefecto {
			t.Errorf("ColorEquipo(9999) = %q, want %q", got, colorEquipoPorDefecto)
		}
	})
}

func TestColoresDefinidosParaTreintaEquipos(t *testing.T) {
	if len(coloresEquipo) != 30 {
		t.Errorf("esperaba 30 equipos con color, got %d", len(coloresEquipo))
	}
}

func TestURLLogoEquipo(t *testing.T) {
	got := URLLogoEquipo(141)
	want := "https://www.mlbstatic.com/team-logos/141.svg"
	if got != want {
		t.Errorf("URLLogoEquipo(141) = %q, want %q", got, want)
	}
}

func TestURLFotoPitcher(t *testing.T) {
	got := URLFotoPitcher(608337)
	if !strings.Contains(got, "/people/608337/") {
		t.Errorf("URLFotoPitcher(608337) = %q, no contiene el id", got)
	}
}
