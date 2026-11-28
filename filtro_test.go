package main

import "testing"

func TestNivel(t *testing.T) {
	casos := map[string]string{
		"2026-01-01 ERROR falhou": "ERROR",
		"[warning] disco cheio":   "WARN",
		"info: iniciado":          "INFO",
		"sem nível nenhum":        "",
		"debug_mode=true sem tag": "",
	}
	for linha, esperado := range casos {
		if got := Nivel(linha); got != esperado {
			t.Errorf("Nivel(%q) = %q, esperado %q", linha, got, esperado)
		}
	}
}

func TestFiltroPorNivelMinimo(t *testing.T) {
	f, _ := NovoFiltro("WARN", "")
	if !f.Aceita("ERROR x") || !f.Aceita("WARN y") || f.Aceita("INFO z") {
		t.Fatal("nível mínimo WARN deveria aceitar WARN e acima")
	}
	if f.Aceita("linha sem nível") {
		t.Fatal("linha sem nível não deveria passar com filtro de nível")
	}
}

func TestFiltroPorRegex(t *testing.T) {
	f, _ := NovoFiltro("", "timeout|conexão")
	if !f.Aceita("INFO conexão recusada") || f.Aceita("INFO tudo bem") {
		t.Fatal("regex não funcionou")
	}
}

func TestOpcoesInvalidas(t *testing.T) {
	if _, err := NovoFiltro("GRAVE", ""); err == nil {
		t.Fatal("nível inválido deveria dar erro")
	}
	if _, err := NovoFiltro("", "("); err == nil {
		t.Fatal("regex inválida deveria dar erro")
	}
}
