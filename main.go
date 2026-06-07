package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Aluno struct {
	ID   int     `json:"id"`
	Nome string  `json:"nome"`
	Nota float64 `json:"nota"`
}

var alunos = []Aluno{
	{ID: 1, Nome: "Felipe", Nota: 8.5},
	{ID: 2, Nome: "Pedro", Nota: 7.0},
	{ID: 3, Nome: "João", Nota: 5.5},
}

func listarAlunos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alunos)
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "API de Alunos em Go")
}

func main() {
	http.HandleFunc("/", paginaInicial)
	http.HandleFunc("/alunos", listarAlunos)

	fmt.Println("Servidor rodando em http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
