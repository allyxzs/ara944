package main

import (
	"fmt"
	"math"
)

// Demonstração determinística e offline: três amostras fictícias geradas
// por fórmulas fixas (mídia procedural de brinquedo — nenhum arquivo real,
// nenhuma pessoa real). Data de referência fixa: 2026-12-16.

const dataReferencia = "2026-12-16"

// gerarQuadros monta n quadros a cada passoMs, com funções determinísticas
// do índice — sem aleatoriedade, para a demo ser idêntica a cada execução.
func gerarQuadros(n, passoMs int, f func(i int) Quadro) []Quadro {
	quadros := make([]Quadro, n)
	for i := 0; i < n; i++ {
		q := f(i)
		q.TMs = i * passoMs
		quadros[i] = q
	}
	return quadros
}

// piscada devolve a abertura do olho no quadro i: fecha brevemente a cada
// período quadros (piscada de 2 quadros), como num vídeo comum.
func piscada(i, periodo int) float64 {
	resto := i % periodo
	switch resto {
	case periodo - 2:
		return 0.45
	case periodo - 1:
		return 0.12
	case 0:
		if i == 0 {
			return 0.95
		}
		return 0.55
	default:
		return 0.95
	}
}

// AmostrasDemo devolve as três amostras fictícias da demonstração.
func AmostrasDemo() []Amostra {
	// 1) Vídeo procedural "limpo": luz coerente, borda nítida, pisca
	//    ~18×/min (a cada 33 quadros de 100 ms), ruído estável.
	limpa := Amostra{
		Nome: "Entrevista de estúdio (procedural limpa)",
		Tipo: "video",
		Quadros: gerarQuadros(120, 100, func(i int) Quadro {
			onda := math.Sin(float64(i) * 0.05)
			olho := piscada(i, 33)
			return Quadro{
				LuzEsquerda:      0.62 + 0.02*onda,
				LuzDireita:       0.58 + 0.02*onda,
				BordaNitidez:     0.88 + 0.02*math.Sin(float64(i)*0.3),
				OlhoAbertoEsq:    olho,
				OlhoAbertoDir:    olho,
				RuidoFundo:       0.18 + 0.01*math.Sin(float64(i)*0.7),
				CompressaoBlocos: 0.22 + 0.02*math.Sin(float64(i)*0.2),
			}
		}),
		Metadados: Metadados{
			OrigemDeclarada: "câmera de estúdio (fictícia)", TemMetadados: true,
			AssinaturaProcedencia: true, Reencodificacoes: 1,
		},
	}

	// 2) Vídeo procedural "com artefatos": luz assimétrica cintilante,
	//    borda borrada e oscilante, olhos que nunca fecham e dessincronizam,
	//    fundo que respira, sem metadados.
	artefato := Amostra{
		Nome: "Depoimento viral (procedural com artefatos)",
		Tipo: "video",
		Quadros: gerarQuadros(120, 100, func(i int) Quadro {
			salto := 0.0
			if i%2 == 0 {
				salto = 0.16
			}
			return Quadro{
				LuzEsquerda:      0.78 - salto,
				LuzDireita:       0.38 + salto,
				BordaNitidez:     0.42 + 0.20*math.Sin(float64(i)*1.7),
				OlhoAbertoEsq:    0.97,
				OlhoAbertoDir:    0.68 + 0.10*math.Sin(float64(i)*0.9),
				RuidoFundo:       0.45 + 0.28*math.Sin(float64(i)*2.3),
				CompressaoBlocos: 0.68 + 0.18*math.Sin(float64(i)*1.1),
			}
		}),
		Metadados: Metadados{
			OrigemDeclarada: "desconhecida", TemMetadados: false,
			AssinaturaProcedencia: false, Reencodificacoes: 5,
		},
	}

	// 3) Imagem procedural "ambígua": foto de rua reencodificada muitas
	//    vezes — compressão alta e sem metadados, mas luz e borda decentes.
	//    É o caso que ensina a ressalva: sinal moderado ≠ falso.
	ambigua := Amostra{
		Nome: "Foto de rua reencodificada (procedural ambígua)",
		Tipo: "imagem",
		Quadros: gerarQuadros(12, 100, func(i int) Quadro {
			return Quadro{
				LuzEsquerda:      0.55 + 0.03*math.Sin(float64(i)*0.8),
				LuzDireita:       0.47 + 0.03*math.Sin(float64(i)*0.8),
				BordaNitidez:     0.66 + 0.06*math.Sin(float64(i)*1.3),
				OlhoAbertoEsq:    0.92,
				OlhoAbertoDir:    0.90,
				RuidoFundo:       0.38 + 0.08*math.Sin(float64(i)*1.9),
				CompressaoBlocos: 0.74 + 0.10*math.Sin(float64(i)*0.6),
			}
		}),
		Metadados: Metadados{
			OrigemDeclarada: "rede social (fictícia)", TemMetadados: false,
			AssinaturaProcedencia: false, Reencodificacoes: 6,
		},
	}

	return []Amostra{limpa, artefato, ambigua}
}

// Demo roda a análise das amostras fictícias.
func Demo() (ResultadoDemo, error) {
	relatorios, err := AnalisarVarias(AmostrasDemo())
	if err != nil {
		return ResultadoDemo{}, err
	}
	return ResultadoDemo{
		DataReferencia: dataReferencia, Relatorios: relatorios, Ressalva: ressalva,
	}, nil
}

func imprimirRelatorio(r Relatorio) {
	fmt.Printf("▸ %s [%s · %d quadros · %.1f s]\n", r.Nome, r.Tipo, r.Quadros, float64(r.DuracaoMs)/1000)
	fmt.Printf("  escore de sinais: %.1f/100 — %s\n", r.Escore, r.Classificacao)
	for _, ev := range r.Evidencias {
		fmt.Printf("  - %-26s subescore %5.1f (peso %.1f, nível %s) · %.1f %s\n",
			ev.Rotulo, ev.Subescore, ev.Peso, ev.Nivel, ev.ValorMedido, ev.Unidade)
		fmt.Printf("      %s\n", ev.Descricao)
	}
}

func rodarDemo() error {
	resultado, err := Demo()
	if err != nil {
		return err
	}
	fmt.Printf("ARA 944 — Detecção de Deepfakes · demo de %s (dados fictícios, offline)\n\n", resultado.DataReferencia)
	for _, r := range resultado.Relatorios {
		imprimirRelatorio(r)
		fmt.Println()
	}
	fmt.Println(resultado.Ressalva)
	return nil
}
