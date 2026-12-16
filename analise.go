package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 944 — Detecção de Deepfakes (mídia sintética identificada com evidências).
//
// O núcleo analisa SINAIS numéricos extraídos de mídia procedural de
// brinquedo (quadros descritos por números, não arquivos reais de foto ou
// vídeo): inconsistências de luz entre os lados do rosto, nitidez de borda
// instável, padrão de piscar, ruído de fundo, blocos de compressão e
// metadados/procedência. Cada sinal vira uma evidência listada com valor
// medido e peso; o escore final é a média ponderada dos sinais.
//
// RESSALVA CENTRAL: isto NÃO prova autenticidade nem falsidade. Sinais
// podem faltar numa mídia sintética boa e podem aparecer numa mídia real
// mal iluminada, comprimida ou reencodificada. O relatório serve para
// priorizar revisão humana e busca de procedência — nunca como veredito.

const ressalva = "RESSALVA: este escore NÃO prova autenticidade nem falsidade. " +
	"Ele apenas lista sinais estatísticos em mídia procedural de brinquedo; " +
	"mídia sintética pode não mostrar sinal nenhum e mídia real mal " +
	"iluminada ou muito comprimida pode mostrar vários. Trate como pista " +
	"para revisão humana e verificação de procedência, nunca como veredito."

// Quadro é um instante da mídia descrito por sinais normalizados (0..1).
type Quadro struct {
	TMs              int     `json:"t_ms"`
	LuzEsquerda      float64 `json:"luz_esquerda"`
	LuzDireita       float64 `json:"luz_direita"`
	BordaNitidez     float64 `json:"borda_nitidez"`
	OlhoAbertoEsq    float64 `json:"olho_aberto_esq"`
	OlhoAbertoDir    float64 `json:"olho_aberto_dir"`
	RuidoFundo       float64 `json:"ruido_fundo"`
	CompressaoBlocos float64 `json:"compressao_blocos"`
}

// Metadados descreve procedência declarada (sinal fraco, nunca prova).
type Metadados struct {
	OrigemDeclarada       string `json:"origem_declarada"`
	TemMetadados          bool   `json:"tem_metadados"`
	AssinaturaProcedencia bool   `json:"assinatura_procedencia"`
	Reencodificacoes      int    `json:"reencodificacoes"`
}

// Amostra é a entrada da análise.
type Amostra struct {
	Nome      string    `json:"nome"`
	Tipo      string    `json:"tipo"` // "video" ou "imagem"
	Quadros   []Quadro  `json:"quadros"`
	Metadados Metadados `json:"metadados"`
}

// Evidencia é um sinal analisado, com o valor medido e sua contribuição.
type Evidencia struct {
	Sinal       string  `json:"sinal"`
	Rotulo      string  `json:"rotulo"`
	ValorMedido float64 `json:"valor_medido"`
	Unidade     string  `json:"unidade"`
	Subescore   float64 `json:"subescore"` // 0..100
	Peso        float64 `json:"peso"`
	Nivel       string  `json:"nivel"` // baixo | moderado | alto | nao_aplicavel
	Descricao   string  `json:"descricao"`
}

// Relatorio é o resultado completo de uma amostra.
type Relatorio struct {
	Nome          string      `json:"nome"`
	Tipo          string      `json:"tipo"`
	Quadros       int         `json:"quadros"`
	DuracaoMs     int         `json:"duracao_ms"`
	Escore        float64     `json:"escore"` // 0..100, média ponderada
	Classificacao string      `json:"classificacao"`
	Evidencias    []Evidencia `json:"evidencias"`
	Ressalva      string      `json:"ressalva"`
}

// ResultadoDemo agrupa as amostras fictícias da demonstração.
type ResultadoDemo struct {
	DataReferencia string      `json:"data_referencia"`
	Relatorios     []Relatorio `json:"relatorios"`
	Ressalva       string      `json:"ressalva"`
}

func limitar(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func media(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	soma := 0.0
	for _, v := range valores {
		soma += v
	}
	return soma / float64(len(valores))
}

// desvioPadrao populacional.
func desvioPadrao(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	m := media(valores)
	soma := 0.0
	for _, v := range valores {
		soma += (v - m) * (v - m)
	}
	return math.Sqrt(soma / float64(len(valores)))
}

func arredondar(v float64) float64 { return math.Round(v*10) / 10 }

func nivelDe(subescore float64) string {
	switch {
	case subescore >= 60:
		return "alto"
	case subescore >= 30:
		return "moderado"
	default:
		return "baixo"
	}
}

func classificar(escore float64) string {
	switch {
	case escore >= 75:
		return "sinais fortes de mídia sintética (revisar com urgência)"
	case escore >= 50:
		return "muitos sinais de mídia sintética (revisar)"
	case escore >= 25:
		return "sinais moderados (vale conferir a procedência)"
	default:
		return "poucos sinais (nada conclusivo)"
	}
}

func validar(a Amostra) error {
	if strings.TrimSpace(a.Nome) == "" {
		return fmt.Errorf("amostra sem nome")
	}
	if a.Tipo != "video" && a.Tipo != "imagem" {
		return fmt.Errorf("tipo %q inválido: use \"video\" ou \"imagem\"", a.Tipo)
	}
	minimo := 3
	if a.Tipo == "video" {
		minimo = 5
	}
	if len(a.Quadros) < minimo {
		return fmt.Errorf("amostra %q tem %d quadros; mínimo de %d para %s",
			a.Nome, len(a.Quadros), minimo, a.Tipo)
	}
	for i, q := range a.Quadros {
		campos := map[string]float64{
			"luz_esquerda": q.LuzEsquerda, "luz_direita": q.LuzDireita,
			"borda_nitidez": q.BordaNitidez, "olho_aberto_esq": q.OlhoAbertoEsq,
			"olho_aberto_dir": q.OlhoAbertoDir, "ruido_fundo": q.RuidoFundo,
			"compressao_blocos": q.CompressaoBlocos,
		}
		for nome, v := range campos {
			if math.IsNaN(v) || v < 0 || v > 1 {
				return fmt.Errorf("quadro %d: %s=%.3f fora do intervalo 0..1", i, nome, v)
			}
		}
		if i > 0 && q.TMs <= a.Quadros[i-1].TMs {
			return fmt.Errorf("quadro %d: t_ms=%d não é maior que o anterior (%d)",
				i, q.TMs, a.Quadros[i-1].TMs)
		}
	}
	if a.Metadados.Reencodificacoes < 0 {
		return fmt.Errorf("reencodificacoes não pode ser negativo")
	}
	return nil
}

// Analisar calcula as evidências e o escore ponderado de uma amostra.
func Analisar(a Amostra) (Relatorio, error) {
	if err := validar(a); err != nil {
		return Relatorio{}, err
	}
	qs := a.Quadros
	duracao := qs[len(qs)-1].TMs - qs[0].TMs

	// --- Luz: assimetria entre lados + cintilação entre quadros ---
	var assimetrias, cintilacoes []float64
	for i, q := range qs {
		assimetrias = append(assimetrias, math.Abs(q.LuzEsquerda-q.LuzDireita))
		if i > 0 {
			cintilacoes = append(cintilacoes,
				math.Abs(q.LuzEsquerda-qs[i-1].LuzEsquerda)+
					math.Abs(q.LuzDireita-qs[i-1].LuzDireita))
		}
	}
	assimMedia := media(assimetrias)
	cintMedia := media(cintilacoes)
	// Assimetria até 0.08 é comum (luz lateral); acima de 0.35 é forte.
	// Cintilação média até 0.04 é estável; acima de 0.30 pisca como neon.
	subLuz := limitar((assimMedia-0.08)/0.27, 0, 1)*60 +
		limitar((cintMedia-0.04)/0.26, 0, 1)*40
	evLuz := Evidencia{
		Sinal: "luz", Rotulo: "Luz inconsistente",
		ValorMedido: arredondar(assimMedia * 100), Unidade: "% de assimetria média",
		Subescore: arredondar(subLuz), Peso: 3, Nivel: nivelDe(subLuz),
		Descricao: fmt.Sprintf("assimetria média esquerda×direita de %.1f%% e cintilação média de %.1f%% entre quadros; luz de cena real costuma variar devagar e de forma coerente nos dois lados",
			assimMedia*100, cintMedia*100),
	}

	// --- Borda: nitidez média baixa e/ou instável ---
	var bordas []float64
	for _, q := range qs {
		bordas = append(bordas, q.BordaNitidez)
	}
	bordaMedia, bordaDesvio := media(bordas), desvioPadrao(bordas)
	subBorda := limitar((0.75-bordaMedia)/0.45, 0, 1)*55 +
		limitar((bordaDesvio-0.05)/0.20, 0, 1)*45
	evBorda := Evidencia{
		Sinal: "borda", Rotulo: "Bordas instáveis",
		ValorMedido: arredondar(bordaMedia * 100), Unidade: "% de nitidez média de borda",
		Subescore: arredondar(subBorda), Peso: 3, Nivel: nivelDe(subBorda),
		Descricao: fmt.Sprintf("nitidez média de borda de %.1f%% com desvio de %.1f%%; contorno de rosto colado/sintetizado tende a borrar e oscilar quadro a quadro",
			bordaMedia*100, bordaDesvio*100),
	}

	// --- Piscar: taxa de piscadas e simetria dos olhos (só vídeo) ---
	evPiscar := Evidencia{Sinal: "piscar", Rotulo: "Padrão de piscar", Peso: 3}
	if a.Tipo == "imagem" {
		evPiscar.Nivel = "nao_aplicavel"
		evPiscar.Peso = 0
		evPiscar.Unidade = "piscadas/min"
		evPiscar.Descricao = "imagem parada: não há como observar piscadas; sinal ignorado no escore"
	} else {
		piscadas := 0
		fechado := false
		var assimetriaOlhos []float64
		for _, q := range qs {
			abertura := (q.OlhoAbertoEsq + q.OlhoAbertoDir) / 2
			assimetriaOlhos = append(assimetriaOlhos, math.Abs(q.OlhoAbertoEsq-q.OlhoAbertoDir))
			if !fechado && abertura < 0.35 {
				fechado = true
			} else if fechado && abertura > 0.65 {
				fechado = false
				piscadas++
			}
		}
		taxa := 0.0
		if duracao > 0 {
			taxa = float64(piscadas) * 60000 / float64(duracao)
		}
		assimOlhos := media(assimetriaOlhos)
		// Adulto pisca ~12–25×/min. Abaixo de 4 ou acima de 45 é estranho
		// (em clipe curto a estimativa é grosseira — por isso o peso é 3,
		// não decisivo sozinho).
		var subTaxa float64
		switch {
		case taxa < 4:
			subTaxa = limitar((4-taxa)/4, 0, 1) * 70
		case taxa > 45:
			subTaxa = limitar((taxa-45)/45, 0, 1) * 70
		case taxa < 10 || taxa > 30:
			subTaxa = 20
		}
		subPiscar := subTaxa + limitar((assimOlhos-0.05)/0.30, 0, 1)*30
		evPiscar.ValorMedido = arredondar(taxa)
		evPiscar.Unidade = "piscadas/min estimadas"
		evPiscar.Subescore = arredondar(subPiscar)
		evPiscar.Nivel = nivelDe(subPiscar)
		evPiscar.Descricao = fmt.Sprintf("%d piscada(s) em %.1f s (≈%.1f/min; faixa típica 12–25/min) e assimetria média entre olhos de %.1f%%; olho que nunca fecha ou pisca fora de ritmo é sinal clássico, mas clipe curto engana",
			piscadas, float64(duracao)/1000, taxa, assimOlhos*100)
	}

	// --- Ruído de fundo: nível e instabilidade ---
	var ruidos []float64
	for _, q := range qs {
		ruidos = append(ruidos, q.RuidoFundo)
	}
	ruidoMedia, ruidoDesvio := media(ruidos), desvioPadrao(ruidos)
	subRuido := limitar((ruidoDesvio-0.03)/0.17, 0, 1)*65 +
		limitar((ruidoMedia-0.55)/0.35, 0, 1)*35
	evRuido := Evidencia{
		Sinal: "ruido", Rotulo: "Ruído de fundo irregular",
		ValorMedido: arredondar(ruidoDesvio * 100), Unidade: "% de desvio do ruído",
		Subescore: arredondar(subRuido), Peso: 2, Nivel: nivelDe(subRuido),
		Descricao: fmt.Sprintf("ruído médio de %.1f%% com desvio de %.1f%%; sensor real tem ruído estável, fundo sintetizado costuma \"respirar\" entre quadros",
			ruidoMedia*100, ruidoDesvio*100),
	}

	// --- Compressão: blocos fortes e variáveis escondem (e imitam) artefato ---
	var blocos []float64
	for _, q := range qs {
		blocos = append(blocos, q.CompressaoBlocos)
	}
	blocoMedia, blocoDesvio := media(blocos), desvioPadrao(blocos)
	subBloco := limitar((blocoMedia-0.45)/0.45, 0, 1)*60 +
		limitar((blocoDesvio-0.04)/0.16, 0, 1)*40
	evBloco := Evidencia{
		Sinal: "compressao", Rotulo: "Blocos de compressão",
		ValorMedido: arredondar(blocoMedia * 100), Unidade: "% de blocagem média",
		Subescore: arredondar(subBloco), Peso: 1.5, Nivel: nivelDe(subBloco),
		Descricao: fmt.Sprintf("blocagem média de %.1f%% (desvio %.1f%%); compressão pesada tanto esconde artefato sintético quanto cria artefato em mídia real — sinal fraco",
			blocoMedia*100, blocoDesvio*100),
	}

	// --- Metadados/procedência: ausência é pista fraca, presença não prova ---
	subMeta := 0.0
	var notas []string
	if !a.Metadados.TemMetadados {
		subMeta += 45
		notas = append(notas, "sem metadados de captura")
	}
	if !a.Metadados.AssinaturaProcedencia {
		subMeta += 30
		notas = append(notas, "sem assinatura de procedência")
	}
	if a.Metadados.Reencodificacoes >= 3 {
		subMeta += limitar(float64(a.Metadados.Reencodificacoes-2)*8, 0, 25)
		notas = append(notas, fmt.Sprintf("%d reencodificações", a.Metadados.Reencodificacoes))
	}
	if len(notas) == 0 {
		notas = append(notas, "metadados e assinatura presentes (isso também pode ser forjado)")
	}
	evMeta := Evidencia{
		Sinal: "metadados", Rotulo: "Procedência e metadados",
		ValorMedido: float64(a.Metadados.Reencodificacoes), Unidade: "reencodificações",
		Subescore: arredondar(subMeta), Peso: 1, Nivel: nivelDe(subMeta),
		Descricao: descricaoMetadados(notas, a.Metadados),
	}

	evidencias := []Evidencia{evLuz, evBorda, evPiscar, evRuido, evBloco, evMeta}
	somaPonderada, somaPesos := 0.0, 0.0
	for _, ev := range evidencias {
		somaPonderada += ev.Subescore * ev.Peso
		somaPesos += ev.Peso
	}
	escore := 0.0
	if somaPesos > 0 {
		escore = arredondar(somaPonderada / somaPesos)
	}

	return Relatorio{
		Nome: a.Nome, Tipo: a.Tipo, Quadros: len(qs), DuracaoMs: duracao,
		Escore: escore, Classificacao: classificar(escore),
		Evidencias: evidencias, Ressalva: ressalva,
	}, nil
}

func descricaoMetadados(notas []string, m Metadados) string {
	if m.TemMetadados && m.AssinaturaProcedencia {
		return strings.Join(notas, "; ") +
			"; procedência assinada ajuda a conferir a origem, mas não prova que o conteúdo é verdadeiro"
	}
	return strings.Join(notas, "; ") +
		"; ausência de metadados é comum em rede social e NÃO indica falsidade sozinha"
}

// AnalisarVarias analisa uma lista e ordena do maior escore para o menor
// (desempate pelo nome, para ser determinístico).
func AnalisarVarias(amostras []Amostra) ([]Relatorio, error) {
	if len(amostras) == 0 {
		return nil, fmt.Errorf("nenhuma amostra para analisar")
	}
	relatorios := make([]Relatorio, 0, len(amostras))
	for _, a := range amostras {
		r, err := Analisar(a)
		if err != nil {
			return nil, err
		}
		relatorios = append(relatorios, r)
	}
	sort.SliceStable(relatorios, func(i, j int) bool {
		if relatorios[i].Escore != relatorios[j].Escore {
			return relatorios[i].Escore > relatorios[j].Escore
		}
		return relatorios[i].Nome < relatorios[j].Nome
	})
	return relatorios, nil
}
