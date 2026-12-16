package main

import (
	"strings"
	"testing"
)

func evidenciaDe(t *testing.T, r Relatorio, sinal string) Evidencia {
	t.Helper()
	for _, ev := range r.Evidencias {
		if ev.Sinal == sinal {
			return ev
		}
	}
	t.Fatalf("evidência %q não encontrada em %+v", sinal, r.Evidencias)
	return Evidencia{}
}

func TestDemoOrdenaESeparaAmostras(t *testing.T) {
	resultado, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	if resultado.DataReferencia != "2026-12-16" {
		t.Errorf("data de referência = %q", resultado.DataReferencia)
	}
	if len(resultado.Relatorios) != 3 {
		t.Fatalf("esperava 3 relatórios, veio %d", len(resultado.Relatorios))
	}
	// Ordenado do maior escore para o menor: artefatos > ambígua > limpa.
	nomes := []string{resultado.Relatorios[0].Nome, resultado.Relatorios[1].Nome, resultado.Relatorios[2].Nome}
	if !strings.Contains(nomes[0], "artefatos") || !strings.Contains(nomes[1], "ambígua") ||
		!strings.Contains(nomes[2], "limpa") {
		t.Errorf("ordem inesperada: %v", nomes)
	}
	artefato, ambigua, limpa := resultado.Relatorios[0], resultado.Relatorios[1], resultado.Relatorios[2]
	if artefato.Escore < 60 {
		t.Errorf("amostra com artefatos deveria passar de 60, deu %.1f", artefato.Escore)
	}
	if limpa.Escore > 20 {
		t.Errorf("amostra limpa deveria ficar abaixo de 20, deu %.1f", limpa.Escore)
	}
	if ambigua.Escore <= limpa.Escore || ambigua.Escore >= artefato.Escore {
		t.Errorf("ambígua (%.1f) deveria ficar entre limpa (%.1f) e artefatos (%.1f)",
			ambigua.Escore, limpa.Escore, artefato.Escore)
	}
	for _, r := range resultado.Relatorios {
		if len(r.Evidencias) != 6 {
			t.Errorf("%s: esperava 6 evidências, veio %d", r.Nome, len(r.Evidencias))
		}
		if !strings.Contains(r.Ressalva, "NÃO prova autenticidade") {
			t.Errorf("%s: ressalva ausente", r.Nome)
		}
	}
}

func TestSinaisDaAmostraComArtefatos(t *testing.T) {
	resultado, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	artefato := resultado.Relatorios[0]
	for _, sinal := range []string{"luz", "borda", "piscar"} {
		ev := evidenciaDe(t, artefato, sinal)
		if ev.Nivel != "alto" {
			t.Errorf("sinal %s deveria ser alto, veio %s (subescore %.1f)", sinal, ev.Nivel, ev.Subescore)
		}
		if ev.Descricao == "" || ev.Unidade == "" {
			t.Errorf("sinal %s sem descrição/unidade", sinal)
		}
	}
	if ev := evidenciaDe(t, artefato, "piscar"); ev.ValorMedido != 0 {
		t.Errorf("olho que nunca fecha: piscadas/min deveria ser 0, veio %.1f", ev.ValorMedido)
	}
}

func TestAmostraLimpaPiscaNaFaixaTipica(t *testing.T) {
	resultado, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	limpa := resultado.Relatorios[2]
	ev := evidenciaDe(t, limpa, "piscar")
	if ev.ValorMedido < 10 || ev.ValorMedido > 25 {
		t.Errorf("piscadas/min da limpa = %.1f, fora da faixa típica", ev.ValorMedido)
	}
	if ev.Nivel != "baixo" {
		t.Errorf("piscar da limpa deveria ser baixo, veio %s (%.1f)", ev.Nivel, ev.Subescore)
	}
}

func TestImagemIgnoraPiscar(t *testing.T) {
	resultado, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	ambigua := resultado.Relatorios[1]
	ev := evidenciaDe(t, ambigua, "piscar")
	if ev.Nivel != "nao_aplicavel" || ev.Peso != 0 {
		t.Errorf("imagem: piscar deveria ser nao_aplicavel com peso 0, veio %s/%.1f", ev.Nivel, ev.Peso)
	}
}

func TestMetadadosSaoSinalFraco(t *testing.T) {
	base := AmostrasDemo()[0] // limpa, com metadados e assinatura
	semMeta := base
	semMeta.Metadados = Metadados{OrigemDeclarada: "desconhecida"}
	rBase, err := Analisar(base)
	if err != nil {
		t.Fatal(err)
	}
	rSem, err := Analisar(semMeta)
	if err != nil {
		t.Fatal(err)
	}
	// Tirar metadados sobe o escore, mas pouco: ausência não é prova.
	if rSem.Escore <= rBase.Escore {
		t.Errorf("sem metadados (%.1f) deveria passar da base (%.1f)", rSem.Escore, rBase.Escore)
	}
	if rSem.Escore-rBase.Escore > 10 {
		t.Errorf("metadados pesaram demais: +%.1f pontos", rSem.Escore-rBase.Escore)
	}
}

func TestValidacao(t *testing.T) {
	boa := AmostrasDemo()[0]
	casos := map[string]func(*Amostra){
		"sem nome":       func(a *Amostra) { a.Nome = " " },
		"tipo inválido":  func(a *Amostra) { a.Tipo = "audio" },
		"poucos quadros": func(a *Amostra) { a.Quadros = a.Quadros[:3] },
		"valor fora de 0..1": func(a *Amostra) {
			a.Quadros = append([]Quadro{}, a.Quadros...)
			a.Quadros[0].LuzEsquerda = 1.4
		},
		"tempo não crescente": func(a *Amostra) {
			a.Quadros = append([]Quadro{}, a.Quadros...)
			a.Quadros[2].TMs = a.Quadros[1].TMs
		},
		"reencodificações negativas": func(a *Amostra) { a.Metadados.Reencodificacoes = -1 },
	}
	for nome, mutar := range casos {
		a := boa
		mutar(&a)
		if _, err := Analisar(a); err == nil {
			t.Errorf("caso %q deveria falhar", nome)
		}
	}
	if _, err := AnalisarVarias(nil); err == nil {
		t.Error("lista vazia deveria falhar")
	}
}

func TestClassificacaoNasFronteiras(t *testing.T) {
	casos := map[float64]string{
		0: "poucos", 24.9: "poucos", 25: "moderados", 49.9: "moderados",
		50: "muitos", 74.9: "muitos", 75: "fortes", 100: "fortes",
	}
	for escore, trecho := range casos {
		if got := classificar(escore); !strings.Contains(got, trecho) {
			t.Errorf("classificar(%.1f) = %q, esperava conter %q", escore, got, trecho)
		}
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	a, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Relatorios {
		if a.Relatorios[i].Escore != b.Relatorios[i].Escore ||
			a.Relatorios[i].Nome != b.Relatorios[i].Nome {
			t.Errorf("demo não determinística no relatório %d", i)
		}
	}
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Error("grafico.svg não é determinístico byte a byte")
	}
	for _, trecho := range []string{"<svg", "ARA 944", "NÃO prova autenticidade", "2026-12-16"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}

func TestDecodificarAmostrasObjetoELista(t *testing.T) {
	objeto := []byte(`{"nome":"X","tipo":"imagem","quadros":[],"metadados":{}}`)
	amostras, err := decodificarAmostras(objeto)
	if err != nil || len(amostras) != 1 || amostras[0].Nome != "X" {
		t.Errorf("objeto: amostras=%+v err=%v", amostras, err)
	}
	lista := []byte(`[{"nome":"A","tipo":"imagem","quadros":[],"metadados":{}},
	                  {"nome":"B","tipo":"video","quadros":[],"metadados":{}}]`)
	amostras, err = decodificarAmostras(lista)
	if err != nil || len(amostras) != 2 {
		t.Errorf("lista: amostras=%+v err=%v", amostras, err)
	}
	if _, err := decodificarAmostras([]byte("{quebrado")); err == nil {
		t.Error("JSON quebrado deveria falhar")
	}
}
