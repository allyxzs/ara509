# ARA 509 — Maternidade & Bebês

![Demonstração do ARA 509](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 509">

**O álbum do bebê que também faz as contas: semanas de gestação, enxoval no varal, mamadas e soninhos — tudo guardado só na sua máquina.**

> ⚠️ **Ressalva importante:** o ARA 509 é uma ferramenta de **organização pessoal**. Ele **não substitui acompanhamento pré-natal nem pediátrico**, não diagnostica e não orienta conduta. Semanas, DPP estimada, intervalos e percentuais são apenas contas de calendário e contagens sobre o que você registrou — ele não diz o que é "normal", não avalia crescimento, amamentação ou sono, e não recomenda nada. Dúvidas sobre gestação, parto, amamentação ou o bebê são para a equipe que acompanha vocês.

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5090`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há conta, nuvem nem IA — os dados são os que você coloca no arquivo JSON.

## O que faz

- **Gestação** — a partir da **DUM** (data da última menstruação) ou da **DPP** (data provável do parto) que você informar, calcula semanas e dias em relação a uma data de referência, o trimestre de calendário (1º: até 13 semanas; 2º: 14–27; 3º: 28+), os dias até a DPP e o percentual das 40 semanas. A DPP estimada usa a conta usual de 280 dias a partir da DUM — quem define a data provável do parto é o pré-natal, e a dele é a que vale.
- **Enxoval** — checklist por categoria (roupinhas, higiene, quarto, passeio…): quantos itens prontos, percentual completo geral e por categoria, e a lista do que ainda falta.
- **Amamentação** — registro das mamadas do dia (hora de início, duração, lado): quantidade, tempo total, intervalos entre inícios e intervalo médio. Só contagem, sem julgamento.
- **Sono** — trechos registrados (início/fim, inclusive cruzando a meia-noite): quantidade, total e maior trecho.
- **Consultas** — próximas consultas de pré-natal/pediatria a partir da data de referência, com quantos dias faltam.
- **Interface web** em forma de álbum de bebê: varal de roupinhas balançando na parede, fotos polaroid com fita adesiva, o enxoval pendurado num segundo varal (roupinha colorida = pronto, contorno tracejado = falta) e formulário para contar as semanas pela API local.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte: régua das 40 semanas e barras do enxoval por categoria.

## Exemplo conferido (demo)

`./bin/ara509 demo` usa dados fictícios fixos (referência 2026-12-15, DUM 2026-07-07) e imprime exatamente:

```text
ARA 509 — Maternidade & Bebês (demo local, dados fictícios)
Família de exemplo · referência 2026-12-15
Gestação pela DUM informada 2026-07-07: 23 semanas e 0 dias (161 dias, 2º trimestre de calendário)
DPP estimada pela conta de 280 dias: 2027-04-13 (daqui a 119 dias) · 57.5% das 40 semanas
Enxoval: 8 de 12 itens prontos (66.7%)
  higiene    3/4 · 75.0%
  passeio    0/2 · 0.0%
  quarto     2/2 · 100.0%
  roupinhas  3/4 · 75.0%
Ainda faltam: Manta de algodão, Pomada para assadura, Carrinho, Bebê-conforto
Mamadas registradas no dia: 6 · total 1h46 · intervalo médio entre inícios 181 min · última às 21:15
Sono registrado: 4 trechos · total 7h20 · maior trecho 2h30
Próxima consulta: Pré-natal em 2026-12-22 (UBS do bairro), daqui a 7 dias
Ressalva: Organização pessoal apenas: não substitui acompanhamento pré-natal nem pediátrico, não diagnostica e não orienta conduta. Datas, intervalos e percentuais aqui são contas sobre o que você registrou — dúvidas sobre gestação, amamentação ou sono do bebê são para a equipe que acompanha vocês.
```

![Álbum do ARA 509](assets/print.png)

![Gráfico gerado pelo próprio ARA 509](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara509 demo                                # demonstração determinística offline
./bin/ara509 organizar exemplo/maternidade.json  # resume o caderno JSON
./bin/ara509 organizar meu.json 2026-12-15       # com data de referência
./bin/ara509 gestacao 2026-07-07 2026-12-15      # 23 semanas e 0 dias · DPP estimada 2027-04-13
./bin/ara509 grafico assets/grafico.svg          # regenera o gráfico
./bin/ara509 serve                               # http://127.0.0.1:5090
./bin/ara509 --version
```

O formato do arquivo está em [`exemplo/maternidade.json`](exemplo/maternidade.json): `familia`, `dum` **ou** `dpp` (AAAA-MM-DD), `enxoval[]` (`item`, `categoria`, `pronto`), `mamadas[]` (`inicio` HH:MM, `duracaoMin`, `lado`), `sonos[]` (`inicio`, `fim` em HH:MM) e `consultas[]` (`tipo`, `data`, `local`).

## Interface web e API JSON

`./bin/ara509 serve` sobe só em localhost (`127.0.0.1:5090`):

| Rota | O que devolve |
|---|---|
| `GET /` | álbum de bebê com varal de roupinhas e polaroids |
| `GET /api/health` | `{"ok":true,"agente":"ara509","porta":5090}` |
| `GET /api/demo` | resumo JSON da demo (gestação, enxoval, mamadas, sono, consultas) |
| `POST /api/organizar` | `{"caderno": {...}, "referencia": "2026-12-15"}` → resumo |
| `POST /api/gestacao` | `{"dum":"2026-07-07","referencia":"2026-12-15"}` (ou `dpp`) → semanas/dias + ressalva |

## Testes

```bash
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico com diff byte a byte + demo + exemplo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

São 10 testes cobrindo gestação por DUM e por DPP (bordas de trimestre e erros de digitação), enxoval (percentual, categorias, faltas), mamadas e sono (intervalos, meia-noite), próximas consultas, ressalva presente, demo e gráfico determinísticos e o servidor (`/api/health`, `/api/demo`, `/api/organizar`, `/api/gestacao`, página). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, gráfico com diff e os comandos `organizar`/`gestacao`.

## Privacidade

Tudo local: nenhum dado da gestação ou do bebê sai da máquina, não há conta, telemetria nem rede externa. O servidor escuta apenas em `127.0.0.1`. Seu arquivo JSON fica onde você o guardar — proteja-o como protegeria o álbum de papel.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
