package mlbapi

import "fmt"

// La MLB Stats API no expone los colores de equipo, por lo que se mantienen
// aquí como dato estático: el color primario oficial de cada franquicia.
const colorEquipoPorDefecto = "#666666"

var coloresEquipo = map[int]string{
	108: "#003263", // Los Angeles Angels
	109: "#A71930", // Arizona Diamondbacks
	110: "#DF4601", // Baltimore Orioles
	111: "#BD3039", // Boston Red Sox
	112: "#0E3386", // Chicago Cubs
	113: "#C6011F", // Cincinnati Reds
	114: "#00385D", // Cleveland Guardians
	115: "#33006F", // Colorado Rockies
	116: "#0C2340", // Detroit Tigers
	117: "#002D62", // Houston Astros
	118: "#004687", // Kansas City Royals
	119: "#005A9C", // Los Angeles Dodgers
	120: "#AB0003", // Washington Nationals
	121: "#002D72", // New York Mets
	133: "#003831", // Athletics
	134: "#27251F", // Pittsburgh Pirates
	135: "#2F241F", // San Diego Padres
	136: "#0C2C56", // Seattle Mariners
	137: "#FD5A1E", // San Francisco Giants
	138: "#C41E3A", // St. Louis Cardinals
	139: "#092C5C", // Tampa Bay Rays
	140: "#003278", // Texas Rangers
	141: "#134A8E", // Toronto Blue Jays
	142: "#002B5C", // Minnesota Twins
	143: "#E81828", // Philadelphia Phillies
	144: "#CE1141", // Atlanta Braves
	145: "#27251F", // Chicago White Sox
	146: "#00A3E0", // Miami Marlins
	147: "#132448", // New York Yankees
	158: "#12284B", // Milwaukee Brewers
}

// ColorEquipo devuelve el color primario del equipo, o un gris neutro si no se conoce.
func ColorEquipo(equipoID int) string {
	if color, ok := coloresEquipo[equipoID]; ok {
		return color
	}
	return colorEquipoPorDefecto
}

// URLLogoEquipo construye la URL del logo oficial del equipo.
func URLLogoEquipo(equipoID int) string {
	return fmt.Sprintf("https://www.mlbstatic.com/team-logos/%d.svg", equipoID)
}

// URLFotoPitcher construye la URL de la foto oficial del lanzador.
func URLFotoPitcher(pitcherID int) string {
	return fmt.Sprintf(
		"https://img.mlbstatic.com/mlb-photos/image/upload/w_213,d_people:generic:headshot:silo:current.png,q_auto:best,f_auto/v1/people/%d/headshot/67/current",
		pitcherID,
	)
}
