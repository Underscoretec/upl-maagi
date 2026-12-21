// Lease contract (contrat de bail), Typst port of "Default Lease Agreement
// Template" with what long legal documents need: running header from page 2,
// "page X of Y", initials boxes on every page, articles kept together, and a
// signature block that never splits. EN/FR from input.language.
#import "maagi.typ": *

#let input = load()
#let d = input.data
#let b = input.branding
#let lang = opt(input, "language", default: "fr")
#let primary = brand-color(b, fallback: "#1e3a5f")
#let L = d.lease
#let ag = d.agency
#let tn = d.tenant
#let pr = d.property

#let t = translator((
  title: (fr: "Contrat de bail à usage", en: "Lease agreement for"),
  between: (fr: "Entre les soussignés :", en: "Between the undersigned:"),
  agrement: (fr: "Agent immobilier agréé par l'État suivant arrêté ministériel", en: "Real estate agent licensed by ministerial order"),
  landlord-role: (fr: "Désignée dans tout ce qui suit « LE BAILLEUR ou L'AGENCE », D'UNE PART ;", en: "Hereinafter « THE LANDLORD or THE AGENCY », OF THE ONE PART;"),
  conj: (fr: "Et", en: "And"),
  tenant-role: (fr: "Désigné(e) dans tout ce qui suit « LE PRENEUR », D'AUTRE PART ;", en: "Hereinafter « THE TENANT », OF THE OTHER PART;"),
  agreed: (fr: "Il a été convenu et arrêté ce qui suit :", en: "It has been agreed as follows:"),
  article: (fr: "Article", en: "Article"),
  a1: (fr: "Objet et désignation", en: "Purpose and description"),
  a2: (fr: "Durée", en: "Term"),
  a3: (fr: "Loyer", en: "Rent"),
  a4: (fr: "Dépôt de garantie", en: "Security deposit"),
  a5: (fr: "Enregistrement et frais", en: "Registration and fees"),
  a6: (fr: "Obligations du preneur", en: "Tenant's obligations"),
  a7: (fr: "Dispositions particulières", en: "Special conditions"),
  a8: (fr: "Dispositions générales", en: "General provisions"),
  done: (fr: "DONT ACTE", en: "IN WITNESS WHEREOF"),
  made-at: (fr: "Fait et passé à", en: "Made at"),
  in-copies: (fr: "En", en: "In"),
  on: (fr: "Le", en: "On"),
  mention: (fr: "Signature précédée de la mention", en: "Signature preceded by the words"),
  landlord: (fr: "LE BAILLEUR", en: "THE LANDLORD"),
  tenant: (fr: "LE PRENEUR", en: "THE TENANT"),
  page: (fr: "Page", en: "Page"),
  of: (fr: "sur", en: "of"),
  initials: (fr: "Paraphes", en: "Initials"),
  contract: (fr: "Contrat", en: "Contract"),
  nothing: (fr: "Néant.", en: "None."),
), lang)

#let footer-text = opt(b, "footer_text", default: "")

#set document(title: t("contract") + " " + L.contractCode)
#set text(font: "Open Sans", size: px(11), fill: rgb("#222222"), lang: lang, hyphenate: true)
#set par(justify: true, leading: 0.55em, spacing: px(8))
#set page(
  paper: paper-of(input),
  margin: (top: 22mm, bottom: 24mm, x: 18mm),
  // Running header from page 2: agency, contract code.
  header: context if here().page() > 1 {
    set text(size: px(8.5), fill: slate.s500)
    grid(columns: (1fr, auto), b.company_name, [#t("contract") #L.contractCode])
    v(-4pt)
    line(length: 100%, stroke: 0.5pt + slate.s300)
  },
  // Every page: initials boxes for both parties and "page X of Y".
  footer: context {
    set text(size: px(8), fill: slate.s500)
    line(length: 100%, stroke: 0.5pt + slate.s300)
    v(-2pt)
    grid(
      columns: (1fr, auto, auto),
      column-gutter: 8pt,
      align: (left + horizon, right + horizon, right + horizon),
      if footer-text != "" { text(size: px(7), footer-text) },
      [#t("initials") :],
      stack(dir: ltr, spacing: 6pt,
        ..(t("landlord"), t("tenant")).map(who => box(width: 26mm, height: 9mm, stroke: 0.5pt + slate.s400, inset: 2pt,
          align(left + top, text(size: px(6), who))))),
    )
    v(-2pt)
    align(center, [#t("page") #counter(page).display() #t("of") #counter(page).final().first()])
  },
)

// Articles: title and body kept together; never split over two pages.
#let n = counter("article")
#let article(key, body) = {
  n.step()
  block(breakable: false, above: px(12), below: px(4), {
    context text(weight: "bold", fill: primary)[
      #upper(t("article")) #n.display() – #upper(if key.len() == 2 and key.starts-with("a") { t(key) } else { key })
    ]
    v(px(4), weak: true)
    body
  })
}

// Title block
#if truthy(opt(b, "logo")) { image(b.logo, height: px(48)) }
#if truthy(opt(ag, "agrement")) {
  align(right, text(size: px(9), style: "italic", fill: rgb("#555555"))[#t("agrement") #ag.agrement])
}
#v(px(10))
#align(center, text(size: px(15), weight: "bold", fill: primary, underline(upper[#t("title") #L.usage])))
#v(px(12))

#t("between")

#if lang == "fr" [
  L'Agence immobilière agréée dénommée « *#ag.name* », #ag.legalInfo, ayant son siège social à #ag.registeredOffice,
  immatriculée au Registre du Commerce d'Abidjan sous le n° #ag.rccm, #ag.postalBox, Tél : #ag.phone, Email : #ag.email,
  représentée par son Gérant, #ag.representative, agissant au nom et comme mandataire de *#d.owner.name*, le propriétaire,
] else [
  The licensed real estate agency « *#ag.name* », #ag.legalInfo, with its registered office at #ag.registeredOffice,
  registered with the Abidjan Trade Register under no. #ag.rccm, #ag.postalBox, Tel: #ag.phone, Email: #ag.email,
  represented by its Manager, #ag.representative, acting in the name and on behalf of *#d.owner.name*, the owner,
]

#align(right, text(style: "italic", weight: "bold", t("landlord-role")))
#t("conj")

#if tn.at("isCompany", default: false) {
  if lang == "fr" [
    La Société *#tn.name*, #tn.legalForm au capital social de #tn.capital, dont le siège social est situé à
    #tn.registeredOffice, immatriculée sous le numéro #tn.rccm, E-mail : #tn.email, représentée par #tn.representative,
  ] else [
    The company *#tn.name*, #tn.legalForm with a share capital of #tn.capital, registered office at #tn.registeredOffice,
    registration no. #tn.rccm, Email: #tn.email, represented by #tn.representative,
  ]
} else {
  if lang == "fr" [
    *#tn.civility #tn.name*, demeurant à #tn.registeredOffice, #tn.idType n° #tn.idNumber, Tél : #tn.phone, Email : #tn.email,
  ] else [
    *#tn.civility #tn.name*, residing at #tn.registeredOffice, #tn.idType no. #tn.idNumber, Tel: #tn.phone, Email: #tn.email,
  ]
}

#align(right, text(style: "italic", weight: "bold", t("tenant-role")))
#t("agreed")

#let rooms = if truthy(opt(pr, "rooms")) [, #pr.rooms] else []
#article("a1", if lang == "fr" [
  Le BAILLEUR donne à bail à usage #L.usage au PRENEUR qui accepte : #pr.description (#pr.type#rooms), sis à #pr.location.
] else [
  The LANDLORD leases to the TENANT, who accepts, for #L.usage use: #pr.description (#pr.type#rooms), located at #pr.location.
])

#article("a2", if lang == "fr" [
  Le présent bail est consenti pour une durée de #L.duration, prenant effet le #L.startDate pour se terminer le
  #L.endDate, #L.renewalClause.
] else [
  This lease is granted for #L.duration, starting on #L.startDate and ending on #L.endDate, #L.renewalClause.
])

#let charges = if truthy(opt(L, "chargesAmount")) {
  if lang == "fr" [, outre les charges locatives de #L.chargesAmount #L.currency] else [, plus service charges of #L.chargesAmount #L.currency]
} else []
#article("a3", if lang == "fr" [
  Le loyer mensuel est fixé à *#L.rentAmountWords (#L.rentAmount) #L.currency*#charges, payable #L.paymentFrequency.
] else [
  The monthly rent is set at *#L.rentAmountWords (#L.rentAmount) #L.currency*#charges, payable #L.paymentFrequency.
])

#article("a4", if lang == "fr" [
  À la signature des présentes, le PRENEUR verse un dépôt de garantie de #d.deposit.amountWords (#d.deposit.amount)
  #L.currency, restituable en fin de bail déduction faite des sommes éventuellement dues.
] else [
  On signing, the TENANT pays a security deposit of #d.deposit.amountWords (#d.deposit.amount) #L.currency, returned at
  the end of the lease less any amounts due.
])

#article("a5", {
  if lang == "fr" [L'enregistrement du présent bail est requis, aux frais du #d.fees.borneBy, à savoir :]
  else [This lease must be registered, at the expense of the #d.fees.borneBy, namely:]
  list(
    if lang == "fr" [DROITS D'ENREGISTREMENT = loyer annuel × #d.fees.registrationRate (+ frais de timbres),]
    else [REGISTRATION DUTIES = annual rent × #d.fees.registrationRate (+ stamp duty),],
    if lang == "fr" [HONORAIRES D'AGENCE = loyer annuel × #d.fees.agencyRate.] else [AGENCY FEES = annual rent × #d.fees.agencyRate.],
  )
})

#article("a6", if lang == "fr" [
  Le PRENEUR s'oblige à jouir paisiblement des lieux loués, à les entretenir, à régler le loyer aux échéances convenues,
  et à affecter les lieux à l'usage #L.usage exclusivement.
] else [
  The TENANT shall use the premises peacefully, maintain them, pay the rent when due, and use the premises for #L.usage
  purposes only.
])

#article("a7", if truthy(opt(L, "specialConditions")) [#L.specialConditions] else [#t("nothing")])

// Standard clauses from the data (title + body), before the general provisions.
#for c in opt(d, "clauses", default: ()) { article(c.title, c.body) }

#article("a8", if lang == "fr" [
  Pour tout ce qui n'est pas prévu aux présentes, les PARTIES s'en remettent aux dispositions légales en vigueur en
  Côte d'Ivoire régissant les baux à usage #L.usage.
] else [
  For anything not provided for herein, the PARTIES refer to the laws in force in Côte d'Ivoire governing #L.usage leases.
])

// Execution and signatures: one unbreakable block.
#let ex = d.execution
#block(breakable: false, above: px(20), {
  align(right, text(style: "italic", weight: "bold", t("done")))
  [#t("made-at") #ex.place \ #t("in-copies") #ex.copies \ #t("on") #ex.date]
  v(px(8))
  align(center, [#t("mention") « #ex.mention »])
  v(px(14))
  grid(columns: (1fr, 1fr), column-gutter: 20mm,
    ..(t("landlord"), t("tenant")).map(who => {
      text(weight: "bold", underline(who))
      v(px(4))
      block(width: 100%, height: 28mm, stroke: 0.5pt + slate.s300, radius: 2pt,
        if who == t("landlord") { align(center + horizon, stamp(b)) })
    }))
})
