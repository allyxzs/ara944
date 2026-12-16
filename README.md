# ARA 944 — Detecção de Deepfakes

![Demonstração do laboratório forense: marcações numeradas aparecendo sobre a foto com artefatos enquanto o escore sobe na prancheta](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 944: foto marcada de caneta vermelha sob uma lupa" width="150" align="right">

**Mídia sintética identificada com evidências — sinal não é veredito.**

O ARA 944 é um laboratório forense local e privado que analisa sinais
numéricos de **mídia procedural de brinquedo** (quadros descritos por
números, não arquivos reais de foto ou vídeo) e lista as evidências atrás
de cada escore: inconsistências de luz, bordas instáveis, padrão de
piscar, ruído de fundo, blocos de compressão e metadados/procedência.
Faz parte da família **9xx — Inteligência & Pesquisa** dos agentes ARA.

> ⚠️ **RESSALVA — leia antes de usar:** este escore **NÃO prova
> autenticidade nem falsidade**. Ele apenas lista sinais estatísticos em
> mídia procedural de brinquedo; mídia sintética pode não mostrar sinal
> nenhum e mídia real mal iluminada ou muito comprimida pode mostrar
> vários. Trate o resultado como pista para revisão humana e verificação
> de procedência, nunca como veredito. Ausência de metadados, por exemplo,
> é comum em rede social e não indica falsidade sozinha — e assinatura de
> procedência presente também pode ser forjada.

## O que ele faz

- **Seis sinais, cada um com evidência listada** (valor medido, subescore
  0–100, peso, nível e explicação em português):
  1. **Luz inconsistente** (peso 3) — assimetria média entre os lados do
     rosto e cintilação entre quadros;
  2. **Bordas instáveis** (peso 3) — nitidez média do contorno e seu
     desvio quadro a quadro;
  3. **Padrão de piscar** (peso 3, só vídeo) — piscadas/minuto estimadas
     (faixa típica de adulto: 12–25/min) e assimetria entre os olhos;
  4. **Ruído de fundo irregular** (peso 2) — nível e instabilidade do
     ruído do fundo;
  5. **Blocos de compressão** (peso 1,5) — blocagem média e variação
     (sinal fraco: compressão tanto esconde quanto imita artefato);
  6. **Procedência e metadados** (peso 1) — metadados de captura,
     assinatura de procedência e número de reencodificações.
- **Escore 0–100** como média ponderada dos sinais, com classificação em
  faixas: *poucos sinais* (< 25), *sinais moderados* (25–49), *muitos
  sinais* (50–74) e *sinais fortes* (≥ 75) — sempre acompanhada da
  ressalva acima.
- **Validação honesta da entrada**: tipo `video` (mínimo de 5 quadros) ou
  `imagem` (mínimo de 3, sinal de piscar marcado como não aplicável),
  sinais normalizados em 0–1 e tempos `t_ms` crescentes.
- **Laboratório web** em `127.0.0.1:9440`: mesa de luz acesa com as fotos
  marcadas de caneta vermelha (círculos numerados por evidência),
  prancheta com a ficha de evidências, saquinhos lacrados na prateleira,
  carimbo "NÃO PROVA AUTENTICIDADE" e controles para sintetizar outra
  amostra na bancada e analisá-la pela API local.
- **Demo determinística e offline** com três amostras fictícias geradas
  por fórmulas fixas (data de referência 2026-12-16): uma limpa, uma com
  artefatos e uma ambígua — a foto reencodificada que ensina por que
  sinal moderado não significa falso.

![Print do laboratório forense: mesa de luz com três fotos marcadas, prancheta de evidências e carimbo da ressalva](assets/print.png)

## Demo (saída real)

```console
$ ./bin/ara944 demo
ARA 944 — Detecção de Deepfakes · demo de 2026-12-16 (dados fictícios, offline)

▸ Depoimento viral (procedural com artefatos) [video · 120 quadros · 11.9 s]
  escore de sinais: 73.8/100 — muitos sinais de mídia sintética (revisar)
  - Luz inconsistente          subescore  75.6 (peso 3.0, nível alto) · 24.0 % de assimetria média
  - Bordas instáveis           subescore  60.7 (peso 3.0, nível alto) · 42.1 % de nitidez média de borda
  - Padrão de piscar           subescore  94.0 (peso 3.0, nível alto) · 0.0 piscadas/min estimadas
  - Ruído de fundo irregular   subescore  64.1 (peso 2.0, nível alto) · 19.8 % de desvio do ruído
  - Blocos de compressão       subescore  52.5 (peso 1.5, nível moderado) · 68.0 % de blocagem média
  - Procedência e metadados    subescore  99.0 (peso 1.0, nível alto) · 5.0 reencodificações

▸ Foto de rua reencodificada (procedural ambígua) [imagem · 12 quadros · 1.1 s]
  escore de sinais: 20.8/100 — poucos sinais (nada conclusivo)

▸ Entrevista de estúdio (procedural limpa) [video · 120 quadros · 11.9 s]
  escore de sinais: 0.0/100 — poucos sinais (nada conclusivo)
```

(cada evidência vem acompanhada da explicação completa no terminal, e a
demo fecha com a ressalva de que o escore não prova autenticidade)

![Gráfico de escores por amostra e por sinal, gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (só biblioteca padrão, zero dependências).

```sh
./bin/ara944 demo                        # três amostras fictícias analisadas
./bin/ara944 analisar exemplo/amostra.json
./bin/ara944 grafico assets/grafico.svg  # SVG determinístico dos escores
./bin/ara944 serve                       # laboratório em http://127.0.0.1:9440
./bin/ara944 --version
./bin/ara944 --help
```

O lançador `bin/ara944` compila o binário Go na primeira chamada (e quando
o código muda). Também há `make build`, `make test`, `make demo`,
`make grafico`, `make serve`, `make assets`, `make check` e `make clean`.

### Formato da amostra

Um objeto JSON (ou uma lista deles), com quadros de sinais normalizados:

```json
{
  "nome": "Clipe recebido por mensagem",
  "tipo": "video",
  "quadros": [
    {"t_ms": 0, "luz_esquerda": 0.66, "luz_direita": 0.44,
     "borda_nitidez": 0.58, "olho_aberto_esq": 0.94, "olho_aberto_dir": 0.94,
     "ruido_fundo": 0.34, "compressao_blocos": 0.52}
  ],
  "metadados": {"origem_declarada": "desconhecida", "tem_metadados": false,
                "assinatura_procedencia": false, "reencodificacoes": 3}
}
```

Veja um exemplo completo e executável em
[`exemplo/amostra.json`](exemplo/amostra.json) (60 quadros, escore 26,7 —
sinais moderados).

## API local

Servidor apenas em `127.0.0.1:9440`, sem rede externa, sem CDN, sem
telemetria:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | página do laboratório forense |
| `/api/health` | GET | `{"ok":true,"agente":"ara944","porta":9440}` |
| `/api/demo` | GET | relatórios das três amostras fictícias + ressalva |
| `/api/analisar` | POST | amostra (objeto ou lista) → relatórios ordenados por escore + ressalva |

## Testes

```sh
make check   # go vet + go test + grafico com diff + demo + exemplo
```

São 14 testes cobrindo o núcleo (ordenação e separação das amostras da
demo, sinais altos na amostra com artefatos, piscar na faixa típica na
limpa, imagem ignorando o sinal de piscar, metadados como sinal fraco,
validação de entrada, fronteiras de classificação), a determinicidade da
demo e do `grafico.svg` (byte a byte) e o servidor (health, demo, POST
válido e inválido, página).

## Privacidade

Tudo roda na sua máquina: servidor só em `127.0.0.1`, nenhum dado sai
daqui, nenhuma integração externa. As amostras são números procedurais —
nenhuma foto ou vídeo real é lido, enviado ou armazenado.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
