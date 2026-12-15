package main

import "fmt"

// Dados fictícios e fixos da demo (offline, determinística).
const DataDemo = "2026-12-15"

func CadernoDemo() Caderno {
	return Caderno{
		Familia: "Família de exemplo",
		DUM:     "2026-07-07",
		Enxoval: []ItemEnxoval{
			{Item: "Bodies RN (6)", Categoria: "roupinhas", Pronto: true},
			{Item: "Macacões P (4)", Categoria: "roupinhas", Pronto: true},
			{Item: "Meinhas e luvinhas", Categoria: "roupinhas", Pronto: true},
			{Item: "Manta de algodão", Categoria: "roupinhas", Pronto: false},
			{Item: "Fraldas RN (pacote)", Categoria: "higiene", Pronto: true},
			{Item: "Lenços umedecidos", Categoria: "higiene", Pronto: true},
			{Item: "Pomada para assadura", Categoria: "higiene", Pronto: false},
			{Item: "Banheira", Categoria: "higiene", Pronto: true},
			{Item: "Berço montado", Categoria: "quarto", Pronto: true},
			{Item: "Colchão do berço", Categoria: "quarto", Pronto: true},
			{Item: "Carrinho", Categoria: "passeio", Pronto: false},
			{Item: "Bebê-conforto", Categoria: "passeio", Pronto: false},
		},
		Mamadas: []Mamada{
			{Inicio: "06:10", DuracaoMin: 18, Lado: "esquerdo"},
			{Inicio: "09:05", DuracaoMin: 15, Lado: "direito"},
			{Inicio: "12:20", DuracaoMin: 20, Lado: "esquerdo"},
			{Inicio: "15:10", DuracaoMin: 14, Lado: "direito"},
			{Inicio: "18:30", DuracaoMin: 22, Lado: "esquerdo"},
			{Inicio: "21:15", DuracaoMin: 17, Lado: "direito"},
		},
		Sonos: []Sono{
			{Inicio: "00:40", Fim: "03:10"},
			{Inicio: "04:00", Fim: "06:00"},
			{Inicio: "13:00", Fim: "14:30"},
			{Inicio: "19:40", Fim: "21:00"},
		},
		Consultas: []Consulta{
			{Tipo: "Pré-natal", Data: "2026-11-18", Local: "UBS do bairro"},
			{Tipo: "Pré-natal", Data: "2026-12-22", Local: "UBS do bairro"},
			{Tipo: "Conhecer a pediatra", Data: "2027-01-20", Local: "Clínica Girassol"},
		},
	}
}

func RodarDemo() string {
	r, _ := Organizar(CadernoDemo(), DataDemo)
	g := r.Gestacao
	s := "ARA 509 — Maternidade & Bebês (demo local, dados fictícios)\n"
	s += fmt.Sprintf("%s · referência %s\n", r.Familia, DataDemo)
	s += fmt.Sprintf("Gestação pela %s %s: %d semanas e %d dias (%d dias, %dº trimestre de calendário)\n",
		g.Base, g.DUM, g.Semanas, g.DiasNaSemana, g.DiasGestacao, g.Trimestre)
	s += fmt.Sprintf("DPP estimada pela conta de 280 dias: %s (daqui a %d dias) · %.1f%% das 40 semanas\n",
		g.DPP, g.DiasAteDPP, g.Percentual40)
	s += fmt.Sprintf("Enxoval: %d de %d itens prontos (%.1f%%)\n", r.Enxoval.Prontos, r.Enxoval.Total, r.Enxoval.Percentual)
	for _, c := range r.Enxoval.Categorias {
		s += fmt.Sprintf("  %-10s %d/%d · %.1f%%\n", c.Categoria, c.Prontos, c.Total, c.Percentual)
	}
	s += "Ainda faltam:"
	for i, item := range r.Enxoval.Faltam {
		if i > 0 {
			s += ","
		}
		s += " " + item
	}
	s += "\n"
	s += fmt.Sprintf("Mamadas registradas no dia: %d · total %s · intervalo médio entre inícios %.0f min · última às %s\n",
		r.Mamadas.Quantidade, FormatarDuracaoMin(r.Mamadas.TotalMin), r.Mamadas.IntervaloMedioMin, r.Mamadas.UltimaInicio)
	s += fmt.Sprintf("Sono registrado: %d trechos · total %s · maior trecho %s\n",
		r.Sono.Quantidade, FormatarDuracaoMin(r.Sono.TotalMin), FormatarDuracaoMin(r.Sono.MaiorTrechoMin))
	if r.ProximaConsulta != nil {
		s += fmt.Sprintf("Próxima consulta: %s em %s (%s), daqui a %d dias\n",
			r.ProximaConsulta.Tipo, r.ProximaConsulta.Data, r.ProximaConsulta.Local, r.ProximaConsulta.DiasAte)
	}
	s += "Ressalva: " + Ressalva + "\n"
	return s
}
