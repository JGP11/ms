package domain

import "testing"

func TestSituacionPlayoffs(t *testing.T) {
	casos := []struct {
		nombre      string
		campeon     bool
		clasificado bool
		eliminado   bool
		want        EstadoAcceso
	}{
		{"campeón de división", true, true, false, AccesoCampeonDivision},
		{"clasificado sin ganar la división", false, true, false, AccesoClasificado},
		{"eliminado", false, false, true, AccesoEliminado},
		{"sin nada decidido", false, false, false, ""},
		{"campeón no aparece como eliminado", true, true, true, AccesoCampeonDivision},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := SituacionPlayoffs(c.campeon, c.clasificado, c.eliminado)
			if got != c.want {
				t.Errorf("SituacionPlayoffs(%v, %v, %v) = %q, want %q",
					c.campeon, c.clasificado, c.eliminado, got, c.want)
			}
		})
	}
}
