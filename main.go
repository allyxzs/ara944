package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 944 — Detecção de Deepfakes (laboratório forense, mesa de luz)
Mídia sintética identificada com evidências: analisa sinais numéricos de
mídia procedural de brinquedo (luz, borda, piscar, ruído, compressão,
metadados) e lista as evidências atrás do escore. NÃO prova autenticidade
nem falsidade — é pista para revisão humana. Local e privado, sem rede.

Uso:
  ./bin/ara944 demo                    três amostras fictícias analisadas
  ./bin/ara944 analisar arquivo.json   analisa a(s) amostra(s) do arquivo
  ./bin/ara944 grafico [arquivo]       SVG dos escores da demo (padrão: stdout)
  ./bin/ara944 serve [--porta N]       laboratório web em 127.0.0.1:9440
  ./bin/ara944 --version               versão
  ./bin/ara944 --help                  esta ajuda

Formato da amostra (veja exemplo/amostra.json):
  {"nome":"...","tipo":"video",
   "quadros":[{"t_ms":0,"luz_esquerda":0.6,"luz_direita":0.58,
               "borda_nitidez":0.88,"olho_aberto_esq":0.95,
               "olho_aberto_dir":0.95,"ruido_fundo":0.18,
               "compressao_blocos":0.22}],
   "metadados":{"origem_declarada":"...","tem_metadados":true,
                "assinatura_procedencia":true,"reencodificacoes":1}}
  O arquivo também pode ser uma lista [amostra, amostra, ...].
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara944", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: analisar arquivo.json")
		}
		amostras, err := lerAmostras(args[1])
		if err != nil {
			return err
		}
		relatorios, err := AnalisarVarias(amostras)
		if err != nil {
			return err
		}
		for _, r := range relatorios {
			imprimirRelatorio(r)
			fmt.Println()
		}
		fmt.Println(ressalva)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}

// lerAmostras aceita um objeto de amostra ou uma lista de amostras.
func lerAmostras(caminho string) ([]Amostra, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	return decodificarAmostras(dados)
}

func decodificarAmostras(dados []byte) ([]Amostra, error) {
	var lista []Amostra
	if err := json.Unmarshal(dados, &lista); err == nil {
		return lista, nil
	}
	var unica Amostra
	if err := json.Unmarshal(dados, &unica); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	return []Amostra{unica}, nil
}
