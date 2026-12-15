package main

import (
	"strings"
	"testing"
)

func TestGestacaoPorDUM(t *testing.T) {
	g, err := CalcularGestacao("2026-07-07", "", "2026-12-15")
	if err != nil {
		t.Fatal(err)
	}
	if g.Semanas != 23 || g.DiasNaSemana != 0 || g.DiasGestacao != 161 {
		t.Fatalf("semanas: %+v", g)
	}
	if g.DPP != "2027-04-13" || g.DiasAteDPP != 119 || g.Trimestre != 2 || g.Percentual40 != 57.5 {
		t.Fatalf("dpp/trimestre/percentual: %+v", g)
	}
	if g.Base != "DUM informada" {
		t.Fatalf("base: %q", g.Base)
	}
}

func TestGestacaoPorDPP(t *testing.T) {
	g, err := CalcularGestacao("", "2027-04-13", "2026-12-15")
	if err != nil {
		t.Fatal(err)
	}
	if g.Semanas != 23 || g.DUM != "2026-07-07" || g.Base != "DPP informada" {
		t.Fatalf("por DPP: %+v", g)
	}
	// trimestres de calendário nas bordas
	for dum, esperado := range map[string]int{"2026-12-01": 1, "2026-09-08": 2, "2026-06-02": 3} {
		g, err := CalcularGestacao(dum, "", "2026-12-15")
		if err != nil || g.Trimestre != esperado {
			t.Fatalf("DUM %s: trimestre %d (esperado %d) err %v", dum, g.Trimestre, esperado, err)
		}
	}
}

func TestGestacaoErros(t *testing.T) {
	if _, err := CalcularGestacao("", "", "2026-12-15"); err == nil {
		t.Fatal("sem DUM nem DPP deveria dar erro")
	}
	if _, err := CalcularGestacao("2027-01-01", "", "2026-12-15"); err == nil {
		t.Fatal("referência anterior à DUM deveria dar erro")
	}
	if _, err := CalcularGestacao("07/07/2026", "", "2026-12-15"); err == nil {
		t.Fatal("formato errado deveria dar erro")
	}
	if _, err := CalcularGestacao("2025-01-01", "", "2026-12-15"); err == nil {
		t.Fatal("conta absurda deveria dar erro")
	}
}

func TestEnxoval(t *testing.T) {
	r, err := Organizar(CadernoDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Enxoval.Prontos != 8 || r.Enxoval.Total != 12 || r.Enxoval.Percentual != 66.7 {
		t.Fatalf("enxoval: %+v", r.Enxoval)
	}
	if len(r.Enxoval.Faltam) != 4 || r.Enxoval.Faltam[0] != "Manta de algodão" {
		t.Fatalf("faltam: %v", r.Enxoval.Faltam)
	}
	// categorias ordenadas por nome: higiene, passeio, quarto, roupinhas
	if len(r.Enxoval.Categorias) != 4 || r.Enxoval.Categorias[0].Categoria != "higiene" ||
		r.Enxoval.Categorias[0].Percentual != 75 || r.Enxoval.Categorias[1].Percentual != 0 {
		t.Fatalf("categorias: %+v", r.Enxoval.Categorias)
	}
	vazio := ResumirEnxoval(nil)
	if vazio.Percentual != 0 || len(vazio.Faltam) != 0 {
		t.Fatalf("enxoval vazio: %+v", vazio)
	}
}

func TestMamadasESono(t *testing.T) {
	r, err := Organizar(CadernoDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.Mamadas.Quantidade != 6 || r.Mamadas.TotalMin != 106 || r.Mamadas.IntervaloMedioMin != 181 ||
		r.Mamadas.UltimaInicio != "21:15" || len(r.Mamadas.IntervalosMin) != 5 || r.Mamadas.IntervalosMin[0] != 175 {
		t.Fatalf("mamadas: %+v", r.Mamadas)
	}
	if r.Sono.Quantidade != 4 || r.Sono.TotalMin != 440 || r.Sono.MaiorTrechoMin != 150 {
		t.Fatalf("sono: %+v", r.Sono)
	}
	// sono cruzando a meia-noite: 23:30 -> 02:10 = 160 min
	sono, err := ResumirSono([]Sono{{Inicio: "23:30", Fim: "02:10"}})
	if err != nil || sono.TotalMin != 160 {
		t.Fatalf("sono meia-noite: %+v %v", sono, err)
	}
	if _, err := ResumirMamadas([]Mamada{{Inicio: "25:00", DuracaoMin: 10}}); err == nil {
		t.Fatal("hora inválida deveria dar erro")
	}
	if FormatarDuracaoMin(440) != "7h20" || FormatarDuracaoMin(45) != "45min" || FormatarDuracaoMin(120) != "2h" {
		t.Fatal("formatação de duração incorreta")
	}
}

func TestConsultasERessalva(t *testing.T) {
	r, err := Organizar(CadernoDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.ProximaConsulta == nil || r.ProximaConsulta.Tipo != "Pré-natal" || r.ProximaConsulta.DiasAte != 7 {
		t.Fatalf("próxima consulta: %+v", r.ProximaConsulta)
	}
	if len(r.ConsultasFuturas) != 2 {
		t.Fatalf("consultas futuras: %+v", r.ConsultasFuturas)
	}
	for _, trecho := range []string{"não substitui acompanhamento pré-natal", "não diagnostica", "não orienta conduta"} {
		if !strings.Contains(r.Ressalva, trecho) {
			t.Fatalf("ressalva sem %q", trecho)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{
		"23 semanas e 0 dias", "DPP estimada pela conta de 280 dias: 2027-04-13",
		"Enxoval: 8 de 12 itens prontos (66.7%)", "Mamadas registradas no dia: 6",
		"Sono registrado: 4 trechos", "daqui a 7 dias", "não substitui acompanhamento pré-natal",
	} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"23 semanas e 0 dias", "66.7%", "roupinhas", "Não substitui pré-natal"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
