// Rent notice (avis d'échéance), Typst port of "Default Rent Notice Template".
// Same data as the Handlebars template; EN/FR from input.language.
#import "maagi.typ": *

#let input = load()
#let d = input.data
#let b = input.branding
#let ag = opt(input, "agency")
#let lang = opt(input, "language", default: "fr")
#let primary = brand-color(b)

#let t = translator((
  badge: (fr: "Avis d'échéance", en: "Rent notice"),
  title: (fr: "Avis d'échéance", en: "Rent notice"),
  tenant: (fr: "Locataire", en: "Tenant"),
  code: (fr: "Code", en: "Code"),
  tel: (fr: "Tél", en: "Tel"),
  number: (fr: "N°", en: "No."),
  period: (fr: "Période", en: "Period"),
  due: (fr: "Échéance", en: "Due"),
  owner-code: (fr: "Code propriétaire", en: "Owner code"),
  nature: (fr: "Nature du bien", en: "Property type"),
  location: (fr: "Situation géographique", en: "Location"),
  contract: (fr: "Code contrat", en: "Contract code"),
  start: (fr: "Date de prise d'effet", en: "Start date"),
  duration: (fr: "Durée du bail", en: "Lease term"),
  rent: (fr: "Loyer mensuel", en: "Monthly rent"),
  charges: (fr: "Charges mensuelles", en: "Monthly charges"),
  mode: (fr: "Mode de règlement", en: "Payment method"),
  col-label: (fr: "Libellé", en: "Item"),
  col-rent: (fr: "Loyer", en: "Rent"),
  col-charges: (fr: "Charges", en: "Charges"),
  col-penalties: (fr: "Pénalités", en: "Penalties"),
  col-total: (fr: "Total", en: "Total"),
  total: (fr: "Montant total", en: "Total amount"),
  words: (fr: "Arrêté la présente facture à la somme de :", en: "This notice is set at the sum of:"),
  signature: (fr: "Service Comptabilité", en: "Accounts Department"),
  dated: (fr: "le", en: ""),
  hq: (fr: "Siège social", en: "Registered office"),
  std: (fr: "Std", en: "Tel"),
  penalty: (
    fr: "Conformément aux dispositions de votre contrat de bail, tout retard de paiement au-delà de la date d'échéance entraînera l'application d'une pénalité de",
    en: "Under your lease, any payment made after the due date incurs a penalty of",
  ),
  penalty-of: (fr: "du montant du loyer mensuel, soit", en: "of the monthly rent, that is"),
  penalty-per: (fr: "par mois de retard.", en: "per month of delay."),
), lang)

#set document(title: t("title") + " " + d.invoiceNumber)
#set text(font: "Open Sans", size: px(11), fill: rgb("#2d3748"), lang: lang,
  top-edge: "ascender", bottom-edge: "descender")
#set par(leading: 0.45em)
#set page(
  paper: paper-of(input),
  margin: (top: px(6 + 28), bottom: px(110), x: px(36)),
  background: {
    place(top, rect(width: 100%, height: px(6), fill: primary))
    place(bottom, agency-footer(b, primary, t, agency: ag))
  },
)

#let upper-label(body, size: px(9), fill: slate.s400) = text(
  size: size, weight: "bold", fill: fill, tracking: 1pt, upper(body),
)

// 1. Header
#grid(
  columns: (1fr, auto),
  align: (left + top, right + top),
  {
    if truthy(opt(b, "logo")) {
      image(b.logo, height: px(52))
    } else {
      text(size: px(18), weight: "bold", fill: primary, b.company_name)
    }
    if truthy(opt(b, "company_tagline")) {
      v(px(2), weak: true)
      text(size: px(10), fill: slate.s400, b.company_tagline)
    }
  },
  {
    box(fill: primary, radius: px(3), inset: (x: px(14), y: px(4)),
      text(size: px(9), weight: "bold", fill: white, tracking: 1.5pt, upper(t("badge"))))
    v(px(4), weak: true)
    let city = if truthy(opt(d, "city")) { d.city } else { "Abidjan" }
    text(size: px(11), fill: slate.s500)[#city, #t("dated") #d.invoiceDate_fmt]
  },
)

#v(px(12))

// 2. Tenant card
#align(right, block(
  width: px(280), fill: slate.s50, stroke: px(1) + slate.s200, radius: px(6),
  inset: (x: px(18), y: px(14)),
  align(left, {
    upper-label(t("tenant"))
    v(px(4), weak: true)
    text(size: px(13), weight: "bold", fill: slate.s800, d.tenant.name)
    if truthy(opt(d.tenant, "code")) [\ #text(size: px(10), fill: slate.s500)[#t("code") : #d.tenant.code]]
    if truthy(opt(d.tenant, "phone")) [\ #text(size: px(11), fill: slate.s500)[#t("tel") : #d.tenant.phone]]
  }),
))

#v(px(16))

// 3. Title and meta pills
#let pill(label, value) = box(
  fill: slate.s100, stroke: px(1) + slate.s200, radius: px(20), inset: (x: px(14), y: px(4)),
  text(size: px(10), fill: slate.s600)[#label #h(px(4)) #text(weight: "bold", fill: slate.s800, value)],
)
#align(center, {
  text(size: px(16), weight: "bold", fill: primary, tracking: 1pt, upper(t("title")))
  v(px(8), weak: true)
  pill(t("number"), d.invoiceNumber)
  h(px(12))
  pill(t("period"), d.period)
  h(px(12))
  pill(t("due"), d.dueDate_fmt)
})

#v(px(16))

// 4. Property details
#let prop = d.property
#let prop-rows = (
  (t("owner-code"), prop.ownerCode),
  (t("nature"), prop.type),
  (t("location"), prop.location),
  ..if truthy(opt(prop, "contractCode")) { ((t("contract"), prop.contractCode),) } else { () },
  (t("start"), opt(prop, "startDate_fmt", default: "")),
  (t("duration"), prop.duration),
  (t("rent"), prop.monthlyRent_fmt),
  ..if truthy(opt(prop, "charges")) { ((t("charges"), prop.charges_fmt),) } else { () },
  (t("mode"), prop.paymentMode),
)
#card(table(
  columns: (36%, 1fr),
  stroke: (x, y) => if y < prop-rows.len() - 1 { (bottom: px(1) + slate.s100) },
  fill: (x, y) => if x == 0 { slate.s50 },
  inset: (x: px(14), y: px(7)),
  ..prop-rows.map(((k, v)) => (text(weight: "semibold", fill: slate.s500, k), text(weight: "medium", fill: slate.s800, v))).flatten(),
))

#v(px(16))

// 5. Line items
#let head(body, right: false) = align(if right { end } else { start },
  text(size: px(9), weight: "semibold", fill: white, tracking: 0.8pt, upper(body)))
#let items = d.items
#card(table(
  columns: (1fr, auto, auto, auto, auto),
  align: (x, y) => if x == 0 { left } else { right },
  inset: (x: px(12), y: px(8)),
  fill: (x, y) => if y == 0 { primary } else if y == items.len() + 1 { slate.s50 },
  stroke: (x, y) => if y > 0 and y < items.len() { (bottom: px(1) + slate.s100) } else if y == items.len() { (bottom: px(2) + slate.s200) },
  table.header(
    head(t("col-label")), head(t("col-rent"), right: true), head(t("col-charges"), right: true),
    head(t("col-penalties"), right: true), head(t("col-total"), right: true),
  ),
  ..items.map(it => (it.label, it.rent_fmt, it.charges_fmt, it.penalties_fmt, it.total_fmt)).flatten(),
  text(weight: "bold", t("total")),
  ..(d.totalRent_fmt, d.totalCharges_fmt, d.totalPenalties_fmt, d.total_fmt).map(v => text(weight: "bold", fill: primary, v)),
))

// 6. Amount in words
#v(px(16))
#block(
  width: 100%, fill: slate.s50, stroke: (left: px(3) + primary), radius: (right: px(6)),
  inset: (x: px(16), y: px(10)),
  text(fill: slate.s600)[#t("words") #text(weight: "bold", fill: slate.s800, d.totalInWords)],
)

// 7. Where to pay (with the reference to quote) beside the signature, so the
// notice stays on one page.
#let signature-box = box(width: px(140), {
  place(center + bottom, dy: px(-6), stamp(b))
  line(length: 100%, stroke: px(1) + slate.s300)
  v(px(2), weak: true)
  align(right, upper-label(if truthy(opt(d, "signatureTitle")) { d.signatureTitle } else { t("signature") }, fill: slate.s400))
})
#v(px(10))
#grid(columns: (1fr, px(150)), column-gutter: px(14), align: (left + top, right + bottom),
  payment-details(ag, reference: opt(d, "invoiceNumber"), lang: lang),
  pad(top: px(30), right: px(6), signature-box),
)

// 8. Penalty notice
#if truthy(opt(d, "penaltyRate")) {
  v(px(8))
  block(
    width: 100%, breakable: false, fill: rgb("#fffbeb"), stroke: px(1) + rgb("#fde68a"), radius: px(6),
    inset: (x: px(16), y: px(8)),
    text(size: px(10), fill: rgb("#92400e"))[
      #text(weight: "bold", fill: rgb("#78350f"))[NB :] #t("penalty")
      #text(weight: "bold", fill: rgb("#78350f"))[#d.penaltyRate%] #t("penalty-of")
      #text(weight: "bold", fill: rgb("#78350f"), d.penaltyAmount_fmt) #t("penalty-per")
    ],
  )
}
