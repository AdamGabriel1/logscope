package main

import (
	"regexp"
	"strings"
)

// Nivel de log reconhecido no texto da linha.
var niveis = []string{"FATAL", "ERROR", "WARN", "INFO", "DEBUG", "TRACE"}

var nivelRe = regexp.MustCompile(`\b(FATAL|ERROR|WARN|WARNING|INFO|DEBUG|TRACE)\b`)

// Nivel devolve o nível da linha em maiúsculas (WARNING vira WARN), ou "" se não houver.
func Nivel(linha string) string {
	m := nivelRe.FindString(strings.ToUpper(linha))
	if m == "WARNING" {
		return "WARN"
	}
	return m
}

// nivelAtinge diz se o nível da linha é igual ou mais grave que o mínimo.
func nivelAtinge(nivel, minimo string) bool {
	if minimo == "" {
		return true
	}
	ordem := map[string]int{}
	for i, n := range niveis {
		ordem[n] = len(niveis) - i // FATAL mais alto
	}
	nv, ok := ordem[nivel]
	return ok && nv >= ordem[minimo]
}

// Filtro combina nível mínimo e expressão regular.
type Filtro struct {
	NivelMinimo string
	Padrao      *regexp.Regexp
}

// NovoFiltro valida as opções. nivel vazio = sem filtro; padrao vazio = sem regex.
func NovoFiltro(nivel, padrao string) (*Filtro, error) {
	f := &Filtro{NivelMinimo: strings.ToUpper(nivel)}
	if f.NivelMinimo == "WARNING" {
		f.NivelMinimo = "WARN"
	}
	if f.NivelMinimo != "" {
		if _, ok := map[string]bool{"FATAL": true, "ERROR": true, "WARN": true, "INFO": true, "DEBUG": true, "TRACE": true}[f.NivelMinimo]; !ok {
			return nil, errNivel(nivel)
		}
	}
	if padrao != "" {
		re, err := regexp.Compile(padrao)
		if err != nil {
			return nil, err
		}
		f.Padrao = re
	}
	return f, nil
}

// Aceita diz se a linha passa pelo filtro.
func (f *Filtro) Aceita(linha string) bool {
	if f.NivelMinimo != "" && !nivelAtinge(Nivel(linha), f.NivelMinimo) {
		return false
	}
	if f.Padrao != nil && !f.Padrao.MatchString(linha) {
		return false
	}
	return true
}

type erroNivel string

func (e erroNivel) Error() string { return "nível inválido: " + string(e) }

func errNivel(n string) error { return erroNivel(n) }
