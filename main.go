// logscope: lê um arquivo de log (ou a entrada padrão), filtra por nível e
// regex, destaca os níveis e pode acompanhar o arquivo em tempo real (-f).
//
//	logscope -nivel ERROR -grep 'timeout' app.log
//	logscope -f -nivel WARN /var/log/app.log
//	cat app.log | logscope -nivel INFO
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	corReset = "\033[0m"
	corVerm  = "\033[31m"
	corAmar  = "\033[33m"
	corAzul  = "\033[36m"
	corCinza = "\033[90m"
)

func colorir(linha, nivel string, usarCor bool) string {
	if !usarCor {
		return linha
	}
	cor := map[string]string{"FATAL": corVerm, "ERROR": corVerm, "WARN": corAmar, "INFO": corAzul, "DEBUG": corCinza, "TRACE": corCinza}[nivel]
	if cor == "" {
		return linha
	}
	return cor + linha + corReset
}

func main() {
	nivel := flag.String("nivel", "", "nível mínimo: FATAL, ERROR, WARN, INFO, DEBUG, TRACE")
	grep := flag.String("grep", "", "expressão regular que a linha deve casar")
	seguir := flag.Bool("f", false, "acompanha o arquivo (como tail -f)")
	semCor := flag.Bool("sem-cor", false, "desliga as cores")
	flag.Parse()

	filtro, err := NovoFiltro(*nivel, *grep)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(2)
	}
	cor := !*semCor && isTerminal()

	var entrada io.Reader = os.Stdin
	if flag.NArg() > 0 {
		arq, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		defer arq.Close()
		entrada = arq
		if *seguir {
			entrada = &seguidor{arq: arq}
		}
	}

	leitor := bufio.NewReader(entrada)
	for {
		linha, err := leitor.ReadString('\n')
		if len(linha) > 0 {
			if l := trimFim(linha); filtro.Aceita(l) {
				fmt.Println(colorir(l, Nivel(l), cor))
			}
		}
		if err == io.EOF && !*seguir {
			return
		}
		if err != nil && err != io.EOF {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	}
}

func trimFim(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

// seguidor lê o arquivo e, no fim, espera novas linhas em vez de encerrar.
type seguidor struct{ arq *os.File }

func (s *seguidor) Read(p []byte) (int, error) {
	for {
		n, err := s.arq.Read(p)
		if n > 0 || err != io.EOF {
			return n, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func isTerminal() bool {
	info, err := os.Stdout.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
