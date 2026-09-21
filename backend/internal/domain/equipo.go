package domain

type Equipo struct {
	ID          int
	Nombre      string
	Abreviatura string
	Liga        Liga
	Division    Division
	Color       string
	LogoURL     string
}
