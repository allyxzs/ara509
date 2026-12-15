// ARA 509 — Maternidade & Bebês. Núcleo local e determinístico: organiza
// datas informadas pela família (DUM ou DPP), checklist do enxoval, registro
// de mamadas e sono e próximas consultas. É só organização e aritmética de
// calendário: NÃO substitui acompanhamento pré-natal nem pediátrico, não
// diagnostica, não orienta conduta e não diz o que é "normal" para ninguém.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const Ressalva = "Organização pessoal apenas: não substitui acompanhamento pré-natal nem pediátrico, não diagnostica e não orienta conduta. Datas, intervalos e percentuais aqui são contas sobre o que você registrou — dúvidas sobre gestação, amamentação ou sono do bebê são para a equipe que acompanha vocês."

// DuracaoReferenciaDias é a conta de calendário usual (40 semanas a partir
// da DUM) usada só para estimar a DPP quando ela não foi informada. Quem
// define a data provável do parto é o acompanhamento pré-natal.
const DuracaoReferenciaDias = 280

type ItemEnxoval struct {
	Item      string `json:"item"`
	Categoria string `json:"categoria"`
	Pronto    bool   `json:"pronto"`
}

type Mamada struct {
	Inicio     string `json:"inicio"` // "HH:MM" no dia do registro
	DuracaoMin int    `json:"duracaoMin"`
	Lado       string `json:"lado,omitempty"` // esquerdo | direito | mamadeira | livre
}

type Sono struct {
	Inicio string `json:"inicio"` // "HH:MM"
	Fim    string `json:"fim"`    // "HH:MM" (se menor que o início, cruza a meia-noite)
}

type Consulta struct {
	Tipo  string `json:"tipo"`
	Data  string `json:"data"` // AAAA-MM-DD
	Local string `json:"local"`
}

// Caderno é o arquivo da família: tudo informado por ela, nada inferido.
type Caderno struct {
	Familia   string        `json:"familia"`
	DUM       string        `json:"dum,omitempty"` // data da última menstruação informada
	DPP       string        `json:"dpp,omitempty"` // data provável do parto informada
	Enxoval   []ItemEnxoval `json:"enxoval"`
	Mamadas   []Mamada      `json:"mamadas"`
	Sonos     []Sono        `json:"sonos"`
	Consultas []Consulta    `json:"consultas"`
}

type Gestacao struct {
	Base         string  `json:"base"` // "DUM informada" | "DPP informada"
	DUM          string  `json:"dum"`
	DPP          string  `json:"dpp"`
	Referencia   string  `json:"referencia"`
	DiasGestacao int     `json:"diasGestacao"`
	Semanas      int     `json:"semanas"`
	DiasNaSemana int     `json:"diasNaSemana"` // 0..6 além das semanas completas
	Trimestre    int     `json:"trimestre"`    // faixa de calendário: 1 (<14s), 2 (14–27s), 3 (28s+)
	DiasAteDPP   int     `json:"diasAteDpp"`
	Percentual40 float64 `json:"percentual40Semanas"`
}

type CategoriaResumo struct {
	Categoria  string  `json:"categoria"`
	Prontos    int     `json:"prontos"`
	Total      int     `json:"total"`
	Percentual float64 `json:"percentual"`
}

type EnxovalResumo struct {
	Prontos    int               `json:"prontos"`
	Total      int               `json:"total"`
	Percentual float64           `json:"percentual"`
	Faltam     []string          `json:"faltam"`
	Itens      []ItemEnxoval     `json:"itens"`
	Categorias []CategoriaResumo `json:"categorias"`
}

type MamadasResumo struct {
	Quantidade        int     `json:"quantidade"`
	TotalMin          int     `json:"totalMin"`
	IntervalosMin     []int   `json:"intervalosMin"`
	IntervaloMedioMin float64 `json:"intervaloMedioMin"`
	UltimaInicio      string  `json:"ultimaInicio,omitempty"`
}

type SonoResumo struct {
	Quantidade     int `json:"quantidade"`
	TotalMin       int `json:"totalMin"`
	MaiorTrechoMin int `json:"maiorTrechoMin"`
}

type ConsultaResumo struct {
	Consulta
	DiasAte int `json:"diasAte"`
}

type Resumo struct {
	Familia          string           `json:"familia"`
	Referencia       string           `json:"referencia"`
	Gestacao         *Gestacao        `json:"gestacao,omitempty"`
	Enxoval          EnxovalResumo    `json:"enxoval"`
	Mamadas          MamadasResumo    `json:"mamadas"`
	Sono             SonoResumo       `json:"sono"`
	ProximaConsulta  *ConsultaResumo  `json:"proximaConsulta,omitempty"`
	ConsultasFuturas []ConsultaResumo `json:"consultasFuturas"`
	Ressalva         string           `json:"ressalva"`
}

func parseData(s, campo string) (time.Time, error) {
	d, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("%s inválida %q (use AAAA-MM-DD)", campo, s)
	}
	return d, nil
}

// CalcularGestacao faz a aritmética de calendário a partir da DUM ou da DPP
// informada, em relação à data de referência. Se as duas vierem, a DUM manda
// (a DPP informada continua sendo a do pré-natal; aqui ela não é recalculada
// por cima da sua). Erro se a referência é anterior ao início ou se a conta
// passa de 45 semanas (provável erro de digitação).
func CalcularGestacao(dum, dpp, referencia string) (Gestacao, error) {
	ref, err := parseData(referencia, "data de referência")
	if err != nil {
		return Gestacao{}, err
	}
	var inicio, fim time.Time
	base := ""
	switch {
	case strings.TrimSpace(dum) != "":
		inicio, err = parseData(dum, "DUM")
		if err != nil {
			return Gestacao{}, err
		}
		fim = inicio.AddDate(0, 0, DuracaoReferenciaDias)
		base = "DUM informada"
	case strings.TrimSpace(dpp) != "":
		fim, err = parseData(dpp, "DPP")
		if err != nil {
			return Gestacao{}, err
		}
		inicio = fim.AddDate(0, 0, -DuracaoReferenciaDias)
		base = "DPP informada"
	default:
		return Gestacao{}, fmt.Errorf("informe a DUM ou a DPP (AAAA-MM-DD)")
	}
	dias := int(ref.Sub(inicio).Hours() / 24)
	if dias < 0 {
		return Gestacao{}, fmt.Errorf("data de referência %s é anterior ao início da conta (%s)", referencia, inicio.Format("2006-01-02"))
	}
	if dias > 45*7 {
		return Gestacao{}, fmt.Errorf("conta passa de 45 semanas (%d dias) — confira a DUM/DPP digitada", dias)
	}
	semanas := dias / 7
	trimestre := 3
	switch {
	case semanas < 14:
		trimestre = 1
	case semanas < 28:
		trimestre = 2
	}
	return Gestacao{
		Base: base, DUM: inicio.Format("2006-01-02"), DPP: fim.Format("2006-01-02"),
		Referencia: referencia, DiasGestacao: dias, Semanas: semanas,
		DiasNaSemana: dias % 7, Trimestre: trimestre,
		DiasAteDPP:   int(fim.Sub(ref).Hours() / 24),
		Percentual40: round1(float64(dias) / DuracaoReferenciaDias * 100),
	}, nil
}

func ResumirEnxoval(itens []ItemEnxoval) EnxovalResumo {
	r := EnxovalResumo{Total: len(itens), Faltam: []string{}, Itens: append([]ItemEnxoval{}, itens...)}
	porCat := map[string]*CategoriaResumo{}
	var ordem []string
	for _, it := range itens {
		cat := it.Categoria
		if cat == "" {
			cat = "geral"
		}
		c, ok := porCat[cat]
		if !ok {
			c = &CategoriaResumo{Categoria: cat}
			porCat[cat] = c
			ordem = append(ordem, cat)
		}
		c.Total++
		if it.Pronto {
			r.Prontos++
			c.Prontos++
		} else {
			r.Faltam = append(r.Faltam, it.Item)
		}
	}
	if r.Total > 0 {
		r.Percentual = round1(float64(r.Prontos) / float64(r.Total) * 100)
	}
	sort.Strings(ordem)
	for _, nome := range ordem {
		c := porCat[nome]
		if c.Total > 0 {
			c.Percentual = round1(float64(c.Prontos) / float64(c.Total) * 100)
		}
		r.Categorias = append(r.Categorias, *c)
	}
	if r.Categorias == nil {
		r.Categorias = []CategoriaResumo{}
	}
	return r
}

func parseHora(s string) (int, error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("hora inválida %q (use HH:MM)", s)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// ResumirMamadas conta as mamadas registradas no dia, soma durações e mede
// os intervalos entre inícios consecutivos (ordenando por hora). Não julga
// se é muito ou pouco — isso é conversa com pediatra/consultora.
func ResumirMamadas(mamadas []Mamada) (MamadasResumo, error) {
	type ordenada struct {
		min int
		m   Mamada
	}
	var lista []ordenada
	r := MamadasResumo{IntervalosMin: []int{}}
	for _, m := range mamadas {
		min, err := parseHora(m.Inicio)
		if err != nil {
			return r, err
		}
		if m.DuracaoMin < 0 {
			return r, fmt.Errorf("duração de mamada negativa em %s", m.Inicio)
		}
		lista = append(lista, ordenada{min, m})
		r.TotalMin += m.DuracaoMin
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].min < lista[j].min })
	r.Quantidade = len(lista)
	soma := 0
	for i := 1; i < len(lista); i++ {
		intervalo := lista[i].min - lista[i-1].min
		r.IntervalosMin = append(r.IntervalosMin, intervalo)
		soma += intervalo
	}
	if len(r.IntervalosMin) > 0 {
		r.IntervaloMedioMin = round1(float64(soma) / float64(len(r.IntervalosMin)))
	}
	if len(lista) > 0 {
		r.UltimaInicio = lista[len(lista)-1].m.Inicio
	}
	return r, nil
}

// ResumirSono soma os trechos registrados; fim menor que início cruza a
// meia-noite (ex.: 23:30 → 02:10 = 160 min).
func ResumirSono(sonos []Sono) (SonoResumo, error) {
	r := SonoResumo{Quantidade: len(sonos)}
	for _, s := range sonos {
		ini, err := parseHora(s.Inicio)
		if err != nil {
			return r, err
		}
		fim, err := parseHora(s.Fim)
		if err != nil {
			return r, err
		}
		dur := fim - ini
		if dur < 0 {
			dur += 24 * 60
		}
		r.TotalMin += dur
		if dur > r.MaiorTrechoMin {
			r.MaiorTrechoMin = dur
		}
	}
	return r, nil
}

// Organizar resume o caderno em relação à data de referência (AAAA-MM-DD).
func Organizar(c Caderno, referencia string) (Resumo, error) {
	ref, err := parseData(referencia, "data de referência")
	if err != nil {
		return Resumo{}, err
	}
	r := Resumo{Familia: c.Familia, Referencia: referencia, Ressalva: Ressalva,
		ConsultasFuturas: []ConsultaResumo{}}
	if strings.TrimSpace(c.DUM) != "" || strings.TrimSpace(c.DPP) != "" {
		g, err := CalcularGestacao(c.DUM, c.DPP, referencia)
		if err != nil {
			return Resumo{}, err
		}
		r.Gestacao = &g
	}
	r.Enxoval = ResumirEnxoval(c.Enxoval)
	mamadas, err := ResumirMamadas(c.Mamadas)
	if err != nil {
		return Resumo{}, err
	}
	r.Mamadas = mamadas
	sono, err := ResumirSono(c.Sonos)
	if err != nil {
		return Resumo{}, err
	}
	r.Sono = sono
	consultas := append([]Consulta(nil), c.Consultas...)
	sort.Slice(consultas, func(i, j int) bool { return consultas[i].Data < consultas[j].Data })
	for _, cons := range consultas {
		d, err := parseData(cons.Data, "data de consulta")
		if err != nil {
			return Resumo{}, err
		}
		dias := int(d.Sub(ref).Hours() / 24)
		if dias >= 0 {
			r.ConsultasFuturas = append(r.ConsultasFuturas, ConsultaResumo{Consulta: cons, DiasAte: dias})
		}
	}
	if len(r.ConsultasFuturas) > 0 {
		primeira := r.ConsultasFuturas[0]
		r.ProximaConsulta = &primeira
	}
	return r, nil
}

func LerCaderno(dados []byte) (Caderno, error) {
	var c Caderno
	if err := json.Unmarshal(dados, &c); err != nil {
		return c, fmt.Errorf("JSON inválido: %w", err)
	}
	return c, nil
}

// FormatarDuracaoMin vira "7h20" / "45min" para leitura humana.
func FormatarDuracaoMin(min int) string {
	if min < 60 {
		return fmt.Sprintf("%dmin", min)
	}
	if min%60 == 0 {
		return fmt.Sprintf("%dh", min/60)
	}
	return fmt.Sprintf("%dh%02d", min/60, min%60)
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
