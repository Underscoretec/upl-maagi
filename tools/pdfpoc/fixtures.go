package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
)

// Fixture is one document to render: a platform template, a language, a paper
// size and the data an assembler would pass.
type Fixture struct {
	ID       string                 `json:"id"`
	Template string                 `json:"template"`
	Language string                 `json:"language"`
	PageSize string                 `json:"page_size"`
	Data     map[string]interface{} `json:"data"`
}

type m = map[string]interface{}

// agencyBranding is the agency the fixtures are rendered for.
func agencyBranding() m {
	return m{
		"company_name":    "Kouamé & Associés Immobilier",
		"company_tagline": "Gestion locative · Transactions · Syndic",
		"company_email":   "contact@kouame-immo.ci",
		"company_phone":   "+225 27 22 41 00 00",
		"company_website": "www.kouame-immo.ci",
		"company_address": "Cocody Riviera 3, Rue des Jardins, 01 BP 1234 Abidjan 01",
		"tax_id":          "CC 1912345 A",
		"primary_color":   "#0F4C81",
		"secondary_color": "#E8EEF5",
		"accent_color":    "#D9822B",
		"footer_text":     "RCCM CI-ABJ-2019-B-12345 · Agrément n° 2019-045/MCLAU · Compte BICICI CI006 01234 000123456789 12",
	}
}

// logoPNG draws a small two-colour logo (a roof over three bars) so templates
// carry a real raster image, inlined as a data URI like resolveLogoDataURI does.
func logoPNG() []byte {
	const w, h = 360, 120
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	blue := color.RGBA{0x0F, 0x4C, 0x81, 0xFF}
	orange := color.RGBA{0xD9, 0x82, 0x2B, 0xFF}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{0xFF, 0xFF, 0xFF, 0x00})
		}
	}
	// roof: triangle over x 10..110, y 10..50
	for y := 10; y < 50; y++ {
		half := (y - 10) * 50 / 40
		for x := 60 - half; x <= 60+half; x++ {
			img.Set(x, y, orange)
		}
	}
	// body
	for y := 50; y < 110; y++ {
		for x := 20; x < 100; x++ {
			img.Set(x, y, blue)
		}
	}
	// three bars to the right (stands in for the word mark)
	for i, bw := range []int{220, 180, 140} {
		y0 := 25 + i*30
		for y := y0; y < y0+16; y++ {
			for x := 125; x < 125+bw; x++ {
				if i == 0 {
					img.Set(x, y, blue)
				} else {
					img.Set(x, y, color.RGBA{0x5B, 0x7F, 0xA6, 0xFF})
				}
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// stampPNG draws a round company seal (two rings).
func stampPNG() []byte {
	const n = 200
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	ink := color.RGBA{0x1F, 0x3A, 0x8A, 0xC0}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := x-n/2, y-n/2
			d := dx*dx + dy*dy
			if (d < 96*96 && d > 88*88) || (d < 70*70 && d > 66*66) {
				img.Set(x, y, ink)
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func stampDataURI() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(stampPNG())
}

func logoDataURI() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(logoPNG())
}

func pick(lang, en, fr string) string {
	if lang == "fr" {
		return fr
	}
	return en
}

func rentNoticeData(lang string) m {
	items := []m{
		{"label": pick(lang, "Rent December 2026", "Loyer décembre 2026"), "rent": 350000, "charges": 25000, "penalties": 0, "total": 375000},
		{"label": pick(lang, "Arrears November 2026", "Arriéré novembre 2026"), "rent": 150000, "charges": 0, "penalties": 17500, "total": 167500},
	}
	return m{
		"invoiceNumber": "AE-2026-12-00417",
		"invoiceDate":   "2026-11-25",
		"dueDate":       "2026-12-05",
		"period":        pick(lang, "December 2026", "Décembre 2026"),
		"city":          "Abidjan",
		"currency":      "XOF",
		"tenant":        m{"name": "Mme Adjoua Brigitte N'Guessan", "code": "LOC-0193", "phone": "+225 07 08 09 10 11"},
		"property": m{
			"ownerCode": "PROP-0042", "type": pick(lang, "3-room apartment (F3)", "Appartement 3 pièces (F3)"),
			"location":     "Cocody Angré 8e tranche, Résidence Les Flamboyants, Bât. B, Apt 12",
			"contractCode": "BAIL-2024-0193", "startDate": "2024-03-01",
			"duration":     pick(lang, "3 years, renewable", "3 ans renouvelables"),
			"monthlyRent":  350000, "charges": 25000,
			"paymentMode":  pick(lang, "Bank transfer or Orange Money", "Virement bancaire ou Orange Money"),
		},
		"items":          items,
		"totalRent":      500000,
		"totalCharges":   25000,
		"totalPenalties": 17500,
		"total":          542500,
		"totalInWords":   pick(lang, "five hundred forty-two thousand five hundred CFA francs", "cinq cent quarante-deux mille cinq cents francs CFA"),
		"penaltyRate":    5,
		"penaltyAmount":  17500,
		"signatureTitle": pick(lang, "Accounts Department", "Service Comptabilité"),
	}
}

func invoiceData(lang string) m {
	return m{
		"invoiceNumber": "FAC-2026-00981",
		"invoiceDate":   "2026-11-25",
		"dueDate":       "2026-12-05",
		"status":        pick(lang, "unpaid", "impayée"),
		"currency":      "XOF",
		"customer": m{
			"name": "Mme Adjoua Brigitte N'Guessan", "company": "", "email": "a.nguessan@example.ci",
			"phone": "+225 07 08 09 10 11", "address": "Cocody Angré 8e tranche", "city": "Abidjan",
		},
		"property": m{"address": "Résidence Les Flamboyants, Bât. B", "unit": "Apt 12", "city": "Abidjan", "state": "", "zipCode": ""},
		"items": []m{
			{"name": pick(lang, "Rent", "Loyer"), "description": pick(lang, "December 2026", "Décembre 2026"), "quantity": 1, "unitPrice": 350000, "taxAmount": 0, "totalAmount": 350000},
			{"name": pick(lang, "Service charges", "Charges locatives"), "description": pick(lang, "Water, security, common areas", "Eau, gardiennage, parties communes"), "quantity": 1, "unitPrice": 25000, "taxAmount": 0, "totalAmount": 25000},
			{"name": pick(lang, "Late fee", "Pénalité de retard"), "description": pick(lang, "November 2026, 5 %", "Novembre 2026, 5 %"), "quantity": 1, "unitPrice": 17500, "taxAmount": 0, "totalAmount": 17500},
		},
		"subtotal":     392500,
		"taxAmount":    0,
		"discount":     0,
		"total":        392500,
		"amountPaid":   100000,
		"balanceDue":   292500,
		"paymentTerms": []string{pick(lang, "Payable by the 5th of the month.", "Payable au plus tard le 5 du mois."), pick(lang, "Orange Money: +225 07 00 00 00 01", "Orange Money : +225 07 00 00 00 01")},
		"notes":        pick(lang, "Thank you for your prompt payment.", "Merci de votre règlement rapide. Pénalité de 5 % au-delà de l'échéance."),
	}
}

func receiptData(lang string) m {
	return m{
		"receiptNumber": "REC-2026-01577",
		"receiptDate":   "2026-11-27",
		"invoiceNumber": "FAC-2026-00981",
		"paymentMethod": "mobile_money",
		"transactionId": "OM261127.1530.A81234",
		"amountPaid":    375000,
		"currency":      "XOF",
		"customer":      m{"name": "Mme Adjoua Brigitte N'Guessan", "email": "a.nguessan@example.ci", "address": "Cocody Angré 8e tranche", "city": "Abidjan"},
		"items": []m{
			{"description": pick(lang, "Rent December 2026", "Loyer décembre 2026"), "details": "BAIL-2024-0193", "amount": 350000},
			{"description": pick(lang, "Service charges December 2026", "Charges décembre 2026"), "details": pick(lang, "Water, security", "Eau, gardiennage"), "amount": 25000},
		},
		"notes": pick(lang, "Received with thanks.", "Pour acquit. Reçu valant quittance pour la période indiquée."),
	}
}

func ownerStatementData(lang string) m {
	tx := []m{}
	bal := 1250000
	type row struct {
		date, typ, en, fr, ref string
		amt                    int
	}
	rows := []row{
		{"2026-11-01", "CHARGE", "Management fee 8 %", "Honoraires de gestion 8 %", "HON-1101", 112000},
		{"2026-11-03", "PAYMENT", "Rent Apt 12 — N'Guessan", "Loyer Apt 12 — N'Guessan", "OM-55120", 350000},
		{"2026-11-04", "PAYMENT", "Rent Apt 7 — Koffi", "Loyer Apt 7 — Koffi", "VIR-88123", 300000},
		{"2026-11-05", "PAYMENT", "Rent shop 2 — Société Ébène SARL", "Loyer magasin 2 — Société Ébène SARL", "CHQ-004512", 450000},
		{"2026-11-08", "CHARGE", "Plumbing repair, Apt 7", "Réparation plomberie, Apt 7", "TRV-2207", 85000},
		{"2026-11-12", "CHARGE", "Electricity common areas (CIE)", "Électricité parties communes (CIE)", "CIE-1126", 42500},
		{"2026-11-15", "PAYMENT", "Rent Apt 3 — Diabaté", "Loyer Apt 3 — Diabaté", "OM-55871", 275000},
		{"2026-11-20", "CHARGE", "Property tax instalment", "Acompte impôt foncier", "IF-2026-4", 150000},
		{"2026-11-28", "CHARGE", "Payout to owner", "Reversement propriétaire", "REV-1128", 900000},
	}
	for _, r := range rows {
		if r.typ == "CHARGE" {
			bal -= r.amt
		} else {
			bal += r.amt
		}
		tx = append(tx, m{"date": r.date, "type": r.typ, "description": pick(lang, r.en, r.fr), "reference": r.ref, "amount": r.amt, "balance": bal})
	}
	return m{
		"statementPeriod": pick(lang, "November 2026", "Novembre 2026"),
		"previousBalance": 1250000,
		"totalCharges":    1289500,
		"totalPayments":   1375000,
		"currentBalance":  bal,
		"amountDue":       0,
		"dueDate":         "2026-12-05",
		"currency":        "XOF",
		"accountHolder": m{"name": "M. Koutou René Kouamé", "accountNumber": "PROP-0042", "address": "Marcory Zone 4, Rue du Canal",
			"city": "Abidjan", "email": "rene.kouame@example.ci", "phone": "+225 05 44 33 22 11"},
		"property":     m{"address": "Résidence Les Flamboyants", "unit": pick(lang, "4 units", "4 lots"), "city": "Abidjan", "state": "Cocody", "zipCode": ""},
		"agingReport":  m{"current": 0, "days30": 0, "days60": 0, "days90": 0, "over90": 0},
		"transactions": tx,
		"paymentInstructions": []string{
			pick(lang, "Payouts are made by bank transfer on the 28th of each month.", "Les reversements sont effectués par virement le 28 de chaque mois."),
			"BICICI CI006 01234 000123456789 12",
		},
		"notes": pick(lang, "Property tax: next instalment due in February 2027.", "Impôt foncier : prochain acompte dû en février 2027."),
	}
}

func renterAccountStatementData(lang string) m {
	type row struct {
		date, en, fr, ref string
		debit, credit     int
	}
	rows := []row{
		{"01/09/2026", "Rent September 2026", "Loyer septembre 2026", "AE-2026-09-00417", 375000, 0},
		{"05/09/2026", "Payment Orange Money", "Paiement Orange Money", "OM-51234", 0, 375000},
		{"01/10/2026", "Rent October 2026", "Loyer octobre 2026", "AE-2026-10-00417", 375000, 0},
		{"10/10/2026", "Payment bank transfer", "Paiement virement", "VIR-77821", 0, 300000},
		{"01/11/2026", "Rent November 2026", "Loyer novembre 2026", "AE-2026-11-00417", 375000, 0},
		{"06/11/2026", "Late fee 5 %", "Pénalité de retard 5 %", "PEN-1106", 17500, 0},
		{"15/11/2026", "Payment Orange Money", "Paiement Orange Money", "OM-55871", 0, 300000},
		{"25/11/2026", "Credit carried forward", "Avoir reporté", "AV-0031", 0, 25000},
	}
	bal := 0
	tx := []m{}
	for _, r := range rows {
		bal += r.debit - r.credit
		e := m{"date": r.date, "label": pick(lang, r.en, r.fr), "reference": r.ref, "balance": bal}
		if r.debit > 0 {
			e["debit"] = r.debit
		}
		if r.credit > 0 {
			e["credit"] = r.credit
		}
		tx = append(tx, e)
	}
	return m{
		"statementDate": "29/11/2026",
		"period":        pick(lang, "1 September 2026 to 30 November 2026", "du 1er septembre 2026 au 30 novembre 2026"),
		"city":          "Abidjan",
		"currency":      "XOF",
		"openingDate":   "01/09/2026",
		"renter":        m{"name": "Mme Adjoua Brigitte N'Guessan", "code": "LOC-0193", "email": "a.nguessan@example.ci", "phone": "+225 07 08 09 10 11"},
		"lease": m{"contractCode": "BAIL-2024-0193", "monthlyRent": 375000, "propertyLocation": "Cocody Angré 8e tranche, Résidence Les Flamboyants, Bât. B, Apt 12",
			"propertyType": pick(lang, "3-room apartment", "Appartement F3"), "startDate": "01/03/2024"},
		"openingBalance":        0,
		"totalCharged":          1142500,
		"totalPaid":             1000000,
		"closingBalance":        bal,
		"closingBalanceInWords": pick(lang, "one hundred forty-two thousand five hundred CFA francs", "cent quarante-deux mille cinq cents francs CFA"),
		"signatureTitle":        pick(lang, "Accounts Department", "Service Comptabilité"),
		"transactions":          tx,
	}
}

func leaseData(lang string) m {
	special := pick(lang,
		"The tenant may not sublet the premises without the landlord's written consent. Minor repairs (taps, bulbs, locks) are borne by the tenant; major repairs (roof, structure, plumbing networks) by the landlord. The tenant shall take out household insurance and provide a certificate each year. Any modification of the premises requires prior written authorisation.",
		"Le PRENEUR ne pourra sous-louer tout ou partie des lieux sans l'accord écrit du BAILLEUR. Les menues réparations (robinetterie, ampoules, serrures) sont à la charge du PRENEUR ; les grosses réparations (toiture, gros œuvre, réseaux) à la charge du BAILLEUR. Le PRENEUR souscrira une assurance multirisque habitation et en justifiera chaque année. Toute transformation des lieux est soumise à l'autorisation préalable et écrite du BAILLEUR. En cas de non-paiement d'un seul terme de loyer à son échéance, et un mois après un commandement de payer resté sans effet, le présent bail sera résilié de plein droit si bon semble au BAILLEUR.")
	return m{
		"agency": m{
			"name": "Kouamé & Associés Immobilier", "agrement": "n° 2019-045/MCLAU du 12 mars 2019",
			"legalInfo": "SARL au capital de 10 000 000 FCFA", "registeredOffice": "Cocody Riviera 3, Rue des Jardins",
			"rccm": "CI-ABJ-2019-B-12345", "postalBox": "01 BP 1234 Abidjan 01", "phone": "+225 27 22 41 00 00",
			"email": "contact@kouame-immo.ci", "representative": "M. Jean-Marc Kouamé",
		},
		"owner":  m{"name": "M. Koutou René Kouamé"},
		"tenant": m{"isCompany": false, "civility": "Mme", "name": "Adjoua Brigitte N'Guessan", "registeredOffice": "Cocody Angré 8e tranche", "idType": "CNI", "idNumber": "CI 0012 3456 78", "phone": "+225 07 08 09 10 11", "email": "a.nguessan@example.ci"},
		"property": m{
			"description": pick(lang, "an apartment on the 2nd floor comprising a living room, two bedrooms, a kitchen and a bathroom", "un appartement au 2e étage comprenant un séjour, deux chambres, une cuisine et une salle d'eau"),
			"type":        pick(lang, "apartment", "appartement"), "rooms": "F3", "location": "Cocody Angré 8e tranche, Résidence Les Flamboyants, Bât. B, Apt 12",
		},
		"lease": m{
			"contractCode": "BAIL-2024-0193", "usage": pick(lang, "residential", "d'habitation"),
			"duration": pick(lang, "three (3) years", "trois (3) ans"), "startDate": "1er mars 2024", "endDate": "28 février 2027",
			"renewalClause":    pick(lang, "renewable by tacit agreement", "renouvelable par tacite reconduction"),
			"rentAmountWords":  pick(lang, "three hundred fifty thousand", "trois cent cinquante mille"),
			"rentAmount":       "350 000", "chargesAmount": "25 000", "currency": "FCFA",
			"paymentFrequency": pick(lang, "monthly and in advance, by the 5th of each month", "mensuellement et d'avance, au plus tard le 5 de chaque mois"),
			"specialConditions": special,
		},
		// Standard clauses the platform lease adds after article 8. The HTML
		// template does not print them; the Typst port does, so the contract
		// runs to several pages (page numbers, running header, keep-together).
		"clauses":   leaseClauses(lang),
		"deposit":   m{"amountWords": pick(lang, "seven hundred thousand", "sept cent mille"), "amount": "700 000"},
		"fees":      m{"borneBy": pick(lang, "tenant", "PRENEUR"), "registrationRate": "2,5 %", "agencyRate": "10 %"},
		"execution": m{"place": "Abidjan", "copies": pick(lang, "three (3) originals", "trois (3) exemplaires originaux"), "date": "29 novembre 2026", "mention": pick(lang, "read and approved", "lu et approuvé")},
	}
}

func leaseClauses(lang string) []m {
	type c struct{ en, fr, enBody, frBody string }
	cs := []c{
		{"Condition of the premises", "État des lieux",
			"A move-in inspection report is drawn up jointly when the keys are handed over and signed by both parties. It is annexed to this lease. Failing such a report, the premises are deemed to have been delivered in good repair. A move-out inspection is carried out under the same conditions when the keys are returned, and the two reports are compared to establish any repairs chargeable to the tenant.",
			"Un état des lieux d'entrée est établi contradictoirement lors de la remise des clés et signé par les deux parties. Il est annexé au présent bail. À défaut, les lieux sont réputés avoir été délivrés en bon état de réparations locatives. Un état des lieux de sortie est établi dans les mêmes conditions lors de la restitution des clés, et la comparaison des deux états détermine les réparations à la charge du PRENEUR."},
		{"Maintenance and repairs", "Entretien et réparations",
			"The tenant carries out routine maintenance and minor repairs, including taps, switches, locks, glazing and the cleaning of drains. The landlord carries out major repairs to the structure, roof, walls and networks, and any repair made necessary by wear or force majeure. The tenant reports without delay any damage requiring the landlord's intervention; failing this, the tenant is liable for the aggravation of the damage.",
			"Le PRENEUR assure l'entretien courant et les menues réparations, notamment la robinetterie, les interrupteurs, les serrures, les vitres et le curage des canalisations. Le BAILLEUR assure les grosses réparations touchant au gros œuvre, à la toiture, aux murs et aux réseaux, ainsi que celles rendues nécessaires par la vétusté ou la force majeure. Le PRENEUR signale sans délai toute dégradation appelant l'intervention du BAILLEUR ; à défaut, il répond de l'aggravation du dommage."},
		{"Works and alterations", "Travaux et transformations",
			"The tenant may not carry out any work altering the layout, structure or fittings of the premises without the landlord's prior written consent. Works carried out with consent remain the property of the landlord at the end of the lease without compensation, unless the landlord asks for the premises to be restored to their original condition at the tenant's expense.",
			"Le PRENEUR ne peut effectuer aucun travail modifiant la distribution, la structure ou les équipements des lieux sans l'accord préalable et écrit du BAILLEUR. Les travaux réalisés avec cet accord restent acquis au BAILLEUR en fin de bail sans indemnité, à moins que celui-ci ne demande la remise des lieux dans leur état d'origine aux frais du PRENEUR."},
		{"Insurance", "Assurance",
			"The tenant insures the premises against rental risks (fire, water damage, explosion) and against third-party liability with a reputable insurer, and provides a certificate on signing and on each anniversary of the lease. Failure to provide the certificate within one month of a formal notice entitles the landlord to terminate the lease.",
			"Le PRENEUR assure les lieux contre les risques locatifs (incendie, dégâts des eaux, explosion) et sa responsabilité civile auprès d'une compagnie notoirement solvable, et en justifie à la signature puis à chaque date anniversaire du bail. Le défaut de justification dans le mois suivant une mise en demeure autorise le BAILLEUR à résilier le bail."},
		{"Subletting and assignment", "Sous-location et cession",
			"The tenant may neither sublet all or part of the premises nor assign this lease without the landlord's prior written consent. Any subletting or assignment made in breach of this clause is void as against the landlord and entitles the landlord to terminate the lease.",
			"Le PRENEUR ne peut ni sous-louer tout ou partie des lieux ni céder le présent bail sans l'accord préalable et écrit du BAILLEUR. Toute sous-location ou cession consentie en violation de la présente clause est inopposable au BAILLEUR et l'autorise à résilier le bail."},
		{"Visits", "Visites",
			"The tenant allows the landlord or the agency to visit the premises to check their condition, on forty-eight hours' notice, and during the last two months of the lease or in case of sale, to show them to prospective tenants or buyers on working days between 9 a.m. and 6 p.m.",
			"Le PRENEUR laisse le BAILLEUR ou l'AGENCE visiter les lieux pour en constater l'état, moyennant un préavis de quarante-huit heures, et, pendant les deux derniers mois du bail ou en cas de vente, les faire visiter aux candidats locataires ou acquéreurs les jours ouvrables de 9 h à 18 h."},
		{"Termination clause", "Clause résolutoire",
			"If a single instalment of rent or charges remains unpaid at its due date, or if the security deposit is not paid, and one month after a formal demand to pay has remained without effect, this lease is terminated automatically if the landlord so wishes, without prejudice to damages. Eviction may then be ordered by simple summary order.",
			"À défaut de paiement d'un seul terme de loyer ou de charges à son échéance, ou de versement du dépôt de garantie, et un mois après un commandement de payer demeuré infructueux, le présent bail est résilié de plein droit si bon semble au BAILLEUR, sans préjudice de tous dommages et intérêts. L'expulsion du PRENEUR peut alors être ordonnée par simple ordonnance de référé."},
		{"Notice", "Congé",
			"Either party may terminate this lease by giving notice by bailiff's writ or registered letter with acknowledgement of receipt: three months' notice for the landlord, who must state a legitimate and serious reason, and one month's notice for the tenant. Rent remains due until the end of the notice period.",
			"Chacune des parties peut mettre fin au présent bail par acte d'huissier ou par lettre recommandée avec accusé de réception, moyennant un préavis de trois mois pour le BAILLEUR, qui doit justifier d'un motif légitime et sérieux, et d'un mois pour le PRENEUR. Le loyer reste dû jusqu'à l'expiration du préavis."},
		{"Address for service", "Élection de domicile",
			"For the performance of this lease, the landlord elects domicile at the agency's registered office and the tenant at the leased premises. Any dispute arising from this lease falls within the jurisdiction of the courts of Abidjan.",
			"Pour l'exécution des présentes, le BAILLEUR fait élection de domicile au siège de l'AGENCE et le PRENEUR dans les lieux loués. Tout litige né du présent bail relève de la compétence des juridictions d'Abidjan."},
	}
	var out []m
	for _, x := range cs {
		out = append(out, m{"title": pick(lang, x.en, x.fr), "body": pick(lang, x.enBody, x.frBody)})
	}
	return out
}

func terminationData(lang string) m {
	return m{
		"title":               pick(lang, "Lease termination notice", "Avis de résiliation de bail"),
		"tenantName":          "Mme Adjoua Brigitte N'Guessan",
		"propertyAddress":     "Cocody Angré 8e tranche, Résidence Les Flamboyants, Bât. B, Apt 12",
		"terminationDate":     "2027-02-28",
		"noticeDays":          90,
		"reason":              pick(lang, "End of the lease term, not renewed by the landlord.", "Arrivée du terme du bail, non renouvelé par le bailleur."),
		"securityDepositInfo": pick(lang, "The deposit of 700,000 FCFA will be returned within 30 days of the move-out inspection, less any amounts due.", "Le dépôt de garantie de 700 000 FCFA sera restitué sous 30 jours après l'état des lieux de sortie, déduction faite des sommes dues."),
		"nextSteps": []string{
			pick(lang, "Book the move-out inspection with the agency.", "Prendre rendez-vous pour l'état des lieux de sortie."),
			pick(lang, "Settle the final water and electricity bills.", "Solder les factures d'eau et d'électricité."),
			pick(lang, "Return all keys on the day of the inspection.", "Restituer toutes les clés le jour de l'état des lieux."),
		},
	}
}

func renewalData(lang string) m {
	return m{
		"letterDate": "2026-11-29",
		"recipient":  m{"name": "Mme Adjoua Brigitte N'Guessan", "address": "Cocody Angré 8e tranche, Résidence Les Flamboyants, Bât. B, Apt 12"},
		"subject":    pick(lang, "Offer to renew your lease BAIL-2024-0193", "Proposition de renouvellement de votre bail BAIL-2024-0193"),
		"body": pick(lang,
			"Your lease ends on 28 February 2027. The owner offers to renew it for three years from 1 March 2027 at a monthly rent of 365,000 FCFA, charges unchanged. Please let us know your decision before 31 December 2026.",
			"Votre bail arrive à échéance le 28 février 2027. Le propriétaire vous propose de le renouveler pour trois ans à compter du 1er mars 2027, moyennant un loyer mensuel de 365 000 FCFA, charges inchangées. Nous vous remercions de nous faire part de votre décision avant le 31 décembre 2026."),
	}
}

// allFixtures lists every document of the baseline: eight platform templates
// in English and French, A4, plus A5 for the templates without their own
// @page size (invoice, receipt).
func allFixtures() []Fixture {
	type spec struct {
		key, template string
		data          func(string) m
		sizes         []string
	}
	specs := []spec{
		{"rent_notice", "Default Rent Notice Template", rentNoticeData, []string{"A4"}},
		{"invoice", "Default Invoice Template", invoiceData, []string{"A4", "A5"}},
		{"receipt", "Default Receipt Template", receiptData, []string{"A4", "A5"}},
		{"owner_statement", "Default Owner Statement Template", ownerStatementData, []string{"A4"}},
		{"renter_account_statement", "Default Renter Account Statement Template", renterAccountStatementData, []string{"A4"}},
		{"lease", "Default Lease Agreement Template", leaseData, []string{"A4"}},
		{"termination_notice", "Termination Notice - Default", terminationData, []string{"A4"}},
		{"renewal_offer", "Lease Renewal Offer - Default", renewalData, []string{"A4"}},
	}
	var out []Fixture
	for _, s := range specs {
		for _, lang := range []string{"en", "fr"} {
			for _, size := range s.sizes {
				out = append(out, Fixture{
					ID: s.key + "_" + lang + "_" + lowerSize(size), Template: s.template, Language: lang, PageSize: size, Data: s.data(lang),
				})
			}
		}
	}
	return out
}

func lowerSize(s string) string {
	if s == "A5" {
		return "a5"
	}
	return "a4"
}
