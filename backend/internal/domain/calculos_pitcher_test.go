package domain

import "testing"

func TestCalcularERA(t *testing.T) {
	tests := []struct {
		name string
		er   int
		ip   float64
		want string
	}{
		{"E1: 3 ER, 9 IP", 3, 9, "3.00"},
		{"E2: 0 ER, 0 IP", 0, 0, "N/A"},
		{"E3: 2 ER, 6 IP", 2, 6, "3.00"},
		{"E4: 5 ER, 4.667 IP", 5, 4.667, "9.64"},
		{"E5: sin salidas", 0, 0, "N/A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularERA(tt.er, tt.ip)
			if got != tt.want {
				t.Errorf("CalcularERA(%d, %f) = %q, want %q", tt.er, tt.ip, got, tt.want)
			}
		})
	}
}

func TestCalcularWHIP(t *testing.T) {
	tests := []struct {
		name  string
		bb, h int
		ip    float64
		want  string
	}{
		{"W1: 3+6, 9 IP", 3, 6, 9, "1.00"},
		{"W2: 0+0, 0 IP", 0, 0, 0, "N/A"},
		{"W3: 4+8, 6 IP", 4, 8, 6, "2.00"},
		{"W4: sin salidas", 0, 0, 0, "N/A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcularWHIP(tt.bb, tt.h, tt.ip)
			if got != tt.want {
				t.Errorf("CalcularWHIP(%d, %d, %f) = %q, want %q", tt.bb, tt.h, tt.ip, got, tt.want)
			}
		})
	}
}

func TestFormatearRecord(t *testing.T) {
	tests := []struct {
		g, p int
		want string
	}{
		{10, 5, "10-5"},
		{0, 0, "0-0"},
		{3, 1, "3-1"},
	}
	for _, tt := range tests {
		got := FormatearRecord(tt.g, tt.p)
		if got != tt.want {
			t.Errorf("FormatearRecord(%d, %d) = %q, want %q", tt.g, tt.p, got, tt.want)
		}
	}
}

func TestAcumularSalidas(t *testing.T) {
	salidas := []SalidaPitcher{
		{Ganado: true, ER: 2, BB: 1, H: 5, IP: 6},
		{Perdido: true, ER: 3, BB: 2, H: 7, IP: 5},
		{Ganado: true, ER: 0, BB: 1, H: 3, IP: 7},
	}
	got := AcumularSalidas(salidas)
	if got.Ganados != 2 {
		t.Errorf("Ganados = %d, want 2", got.Ganados)
	}
	if got.Perdidos != 1 {
		t.Errorf("Perdidos = %d, want 1", got.Perdidos)
	}
	if got.ER != 5 {
		t.Errorf("ER = %d, want 5", got.ER)
	}
	if got.BB != 4 {
		t.Errorf("BB = %d, want 4", got.BB)
	}
	if got.H != 15 {
		t.Errorf("H = %d, want 15", got.H)
	}
	if got.IP != 18 {
		t.Errorf("IP = %f, want 18", got.IP)
	}
}
