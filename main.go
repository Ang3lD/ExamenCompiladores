package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "index.html") })
	http.HandleFunc("/validar", validar)
	http.ListenAndServe(":8080", nil)
}

func esVocal(c byte) bool {
	return c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U'
}

func procesarPlaca(p string) string {
	if len(p) != 7 {
		return "Incorrecta (Longitud distinta de 7)"
	}

	for i := 0; i < 3; i++ {
		if p[i] < 'A' || p[i] > 'Z' {
			return "Incorrecta (Primeros 3 no son letras mayúsculas)"
		}
	}
	for i := 3; i < 7; i++ {
		if p[i] < '0' || p[i] > '9' {
			return "Incorrecta (Últimos 4 no son dígitos)"
		}
	}

	if (esVocal(p[0]) && esVocal(p[1])) || (esVocal(p[1]) && esVocal(p[2])) {
		return "Incorrecta (Vocales consecutivas)"
	}

	return "Correcta"
}

// Nueva estructura para mantener el orden
type Resultado struct {
	Placa  string `json:"placa"`
	Estado string `json:"estado"`
}

func validar(w http.ResponseWriter, r *http.Request) {
	var req struct{ Placas []string }
	json.NewDecoder(r.Body).Decode(&req)

	var res []Resultado
	for _, p := range req.Placas {
		p = strings.TrimSpace(p)
		res = append(res, Resultado{Placa: p, Estado: procesarPlaca(p)})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
