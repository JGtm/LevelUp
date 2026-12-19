package config

import "strings"

// Valeurs textuelles canoniques des variables d'environnement booléennes et du mode
// de LEVELUP_COOKIE_SECURE.
const (
	envValueTrue     = "true"
	envValueFalse    = "false"
	cookieSecureAuto = "auto"
)

// devOriginViteLocalhost est l'origine du serveur de développement Vite, première
// origine CORS par défaut.
const devOriginViteLocalhost = "http://localhost:5173"

// parseEnvLine découpe une ligne KEY=VALUE d'un .env.local. ok est faux pour une
// ligne vide, un commentaire (#) ou une ligne sans clé. Les guillemets simples ou
// doubles qui entourent la valeur sont retirés.
func parseEnvLine(line string) (key, val string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	idx := strings.IndexByte(line, '=')
	if idx <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	val = strings.TrimSpace(line[idx+1:])
	if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
		val = val[1 : len(val)-1]
	}
	return key, val, true
}
