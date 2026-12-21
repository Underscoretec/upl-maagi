// Shared layout of the contract templates (commercial lease, lease renewal),
// the same look as lease_contract.typ: running header from page 2, initials
// boxes and "page X sur Y" on every page, article headings kept with their
// first lines, and an execution block with the signatures that never splits.
// French only: these contracts follow the OHADA Uniform Act wording.
#import "maagi.typ": *

// Page setup, applied with `#show: contract.with(...)`.
#let contract(b, code: "", title: "", paper: "a4", body) = {
  set document(title: title + if code != "" { " " + code } else { "" })
  set text(font: "Open Sans", size: px(10.5), fill: rgb("#222222"), lang: "fr", hyphenate: true)
  set par(justify: true, leading: 0.55em, spacing: px(8))
  set list(indent: 6mm, body-indent: 2mm, spacing: px(5))
  let footer-text = opt(b, "footer_text", default: "")
  set page(
    paper: paper,
    margin: (top: 22mm, bottom: 24mm, x: 18mm),
    header: context if here().page() > 1 {
      set text(size: px(8.5), fill: slate.s500)
      grid(columns: (1fr, auto), b.company_name, [#title #code])
      v(-4pt)
      line(length: 100%, stroke: 0.5pt + slate.s300)
    },
    footer: context {
      set text(size: px(8), fill: slate.s500)
      line(length: 100%, stroke: 0.5pt + slate.s300)
      v(-2pt)
      grid(
        columns: (1fr, auto, auto),
        column-gutter: 8pt,
        align: (left + horizon, right + horizon, right + horizon),
        if footer-text != "" { text(size: px(7), footer-text) },
        [Paraphes :],
        stack(dir: ltr, spacing: 6pt,
          ..("LE BAILLEUR", "LE PRENEUR").map(who => box(width: 26mm, height: 9mm, stroke: 0.5pt + slate.s400, inset: 2pt,
            align(left + top, text(size: px(6), who))))),
      )
      v(-2pt)
      align(center, [Page #counter(page).display() sur #counter(page).final().first()])
    },
  )
  body
}

// Agency logo on the left; on the right the state licence mark "Agent
// immobilier agréé" with the ministerial order number and date, as on the
// agency's paper contracts. The mark must appear: it shows the agency is
// licensed. The number and the date are inputs (dotted blanks when missing).
#let licence-blue = rgb("#1f4e8c")
#let licence-block(ag) = align(center, {
  image(opt(ag, "licenceMark", default: "agent_immobilier_agree.png"), width: 19mm)
  v(px(2), weak: true)
  set par(justify: false, leading: 0.4em)
  text(size: px(10), weight: "bold", style: "italic", fill: licence-blue)[
    Par l'État suivant arrêté ministériel \
    N° #fill-in(opt(ag, "agrementNumber"), width: 28mm) du #fill-in(opt(ag, "agrementDate"), width: 20mm)]
})

#let title-block(b, ag, title, primary) = {
  grid(columns: (1fr, auto), align: (left + top, right + top),
    if truthy(opt(b, "logo")) { image(b.logo, height: px(48)) },
    licence-block(ag))
  v(px(12))
  align(center, text(size: px(15), weight: "bold", fill: primary, underline(upper(title))))
  v(px(12))
}

// Contract term from an ISO start date and a number of months: the end date
// is the day before the same date that many months later, and the duration
// is written out ("un (01) an", "dix-huit (18) mois"). Article 4 of the
// commercial lease and article 1 of the renewal use it, so the dates always
// agree with the duration.
#let mois-fr = ("janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août",
  "septembre", "octobre", "novembre", "décembre")
#let nombres-fr = ("un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit", "neuf", "dix", "onze",
  "douze", "treize", "quatorze", "quinze", "seize", "dix-sept", "dix-huit", "dix-neuf", "vingt",
  "vingt et un", "vingt-deux", "vingt-trois", "vingt-quatre")
#let date-fr(dt) = (if dt.day() == 1 { "1er" } else { str(dt.day()) }) + " " + mois-fr.at(dt.month() - 1) + " " + str(dt.year())
#let parse-iso(s) = {
  let p = s.split("-").map(int)
  datetime(year: p.at(0), month: p.at(1), day: p.at(2))
}
#let days-in-month(y, m) = (if m == 12 { datetime(year: y + 1, month: 1, day: 1) }
  else { datetime(year: y, month: m + 1, day: 1) } - duration(days: 1)).day()
#let add-months(dt, n) = {
  let m0 = dt.month() - 1 + n
  let y = dt.year() + calc.div-euclid(m0, 12)
  let m = calc.rem-euclid(m0, 12) + 1
  datetime(year: y, month: m, day: calc.min(dt.day(), days-in-month(y, m)))
}
#let count-fr(n, unit, units) = {
  let w = if n >= 1 and n <= nombres-fr.len() { nombres-fr.at(n - 1) + " " } else { "" }
  let digits = if n < 10 { "0" + str(n) } else { str(n) }
  w + "(" + digits + ") " + if n > 1 { units } else { unit }
}
// (start, end, duration) as French text; dates given as text are kept.
#let term(startDate, months, endDate: none, durationText: none) = {
  if type(startDate) == str and startDate.len() == 10 and startDate.at(4) == "-" and months != none {
    let start = parse-iso(startDate)
    let n = int(months)
    let dur = if calc.rem(n, 12) == 0 { count-fr(int(n / 12), "an", "ans") } else { count-fr(n, "mois", "mois") }
    (start: date-fr(start), end: date-fr(add-months(start, n) - duration(days: 1)), duration: dur)
  } else {
    (start: startDate, end: endDate, duration: durationText)
  }
}
// "de" before a written duration: "d'un (01) an", "de deux (02) ans".
#let de(words) = if type(words) != str { [de #fill-in(none, width: 25mm)] } else if words.len() > 0 and lower(words.first()) in ("u", "o", "h") { "d’" + words } else { "de " + words }

// "D'UNE PART ;" / "D'AUTRE PART ;" under a party.
#let part(body) = align(right, text(style: "italic", weight: "bold", body))

// Centred heading for a group of articles (TITRE I, RAPPEL...).
#let titre(body, primary) = block(sticky: true, above: px(18), below: px(10),
  align(center, text(size: px(11.5), weight: "bold", fill: primary, tracking: 0.5pt, upper(body))))

// Articles are numbered in order; the heading stays with the article's first
// lines and long articles break across pages like the paper contract.
#let article-no = counter("contract-article")
#let article(title, primary, body) = {
  article-no.step()
  block(sticky: true, above: px(12), below: px(5),
    context text(weight: "bold", fill: primary)[ARTICLE #article-no.display() – #upper(title)])
  body
}
#let sub-heading(body) = block(sticky: true, above: px(8), below: px(4), text(weight: "bold", body))

// The agency (landlord's agent) as a party.
#let agency-party(ag, owner) = [
  L'Agence immobilière agréée dénommée « *#ag.name* », #ag.legalForm au capital de #fill-in(opt(ag, "capital")),
  ayant son siège social à #fill-in(opt(ag, "registeredOffice")), immatriculée au Registre du Commerce et du Crédit
  Mobilier d'Abidjan sous le n° #fill-in(opt(ag, "rccm"))#if truthy(opt(ag, "postalBox")) [, #ag.postalBox]#if truthy(opt(ag, "phone")) [, Tél : #ag.phone]#if truthy(opt(ag, "mobile")) [, Cel : #ag.mobile]#if truthy(opt(ag, "email")) [, Email : #ag.email],
  représentée par son #opt(ag, "representativeTitle", default: "Gérant"), #fill-in(opt(ag, "representative"), width: 45mm),
  agissant en qualité de mandataire dûment habilité de *#fill-in(opt(owner, "name"), width: 45mm)*, propriétaire,
]

// The tenant as a party: a person (entreprenant) or a company. One paragraph
// covers SARL, SA with a board or with a general administrator: the legal form
// and the representative's title come from the data.
#let tenant-party(tn) = if opt(tn, "kind", default: "company") == "individual" [
  #fill-in(opt(tn, "civility"), width: 12mm) *#fill-in(opt(tn, "name"), width: 50mm)*#if truthy(opt(tn, "profession")) [, #tn.profession],
  demeurant à #fill-in(opt(tn, "address")), de nationalité #fill-in(opt(tn, "nationality"), width: 25mm),
  né(e) le #fill-in(opt(tn, "birthDate"), width: 25mm) à #fill-in(opt(tn, "birthPlace"), width: 25mm),
  déclaré(e) sous l'Identifiant Unique numéro #fill-in(opt(tn, "uniqueId")),
  titulaire de la #opt(tn, "idType", default: "Carte Nationale d'Identité") N° #fill-in(opt(tn, "idNumber")),
  établie le #fill-in(opt(tn, "idIssued"), width: 25mm) et expirant le #fill-in(opt(tn, "idExpires"), width: 25mm),
  Cel : #fill-in(opt(tn, "phone"), width: 28mm), Email : #fill-in(opt(tn, "email"), width: 40mm),
] else [
  *#fill-in(opt(tn, "name"), width: 50mm)*#if truthy(opt(tn, "abbreviation")) [ (#tn.abbreviation)], #fill-in(opt(tn, "legalForm"), width: 50mm)
  au capital social de #fill-in(opt(tn, "capitalWords"), width: 30mm) (#fill-in(opt(tn, "capital"), width: 20mm)) Francs CFA,
  ayant son siège social à #fill-in(opt(tn, "registeredOffice")), immatriculée au Registre du Commerce et du Crédit
  Mobilier sous le numéro #fill-in(opt(tn, "rccm")), enregistrée sous l'Identifiant Unique numéro
  #fill-in(opt(tn, "uniqueId")), Téléphone : #fill-in(opt(tn, "phone"), width: 28mm), Email : #fill-in(opt(tn, "email"), width: 40mm),
  représentée par #fill-in(opt(tn, "representative"), width: 50mm), #fill-in(opt(tn, "representativeTitle"), width: 25mm),
  dûment habilité(e) aux fins des présentes,
]

// "DONT ACTE", place and date, and both signature boxes; the agency stamp, when
// the agency has one, goes in the landlord's box.
#let execution(b, ex, intro: "Fait et passé de bonne foi") = block(breakable: false, above: px(22), {
  align(right, text(style: "italic", weight: "bold", "DONT ACTE"))
  v(px(6))
  align(center)[#intro \ En #ex.copies \ À #ex.place, le #ex.date]
  v(px(8))
  align(center, text(style: "italic")[Signature précédée de la mention « #opt(ex, "mention", default: "lu et approuvé") »])
  v(px(14))
  grid(columns: (1fr, 1fr), column-gutter: 20mm,
    ..("LE BAILLEUR", "LE PRENEUR").map(who => {
      text(weight: "bold", underline(who))
      v(px(4))
      block(width: 100%, height: 30mm, stroke: 0.5pt + slate.s300, radius: 2pt,
        if who == "LE BAILLEUR" { align(center + horizon, stamp(b)) })
    }))
})
