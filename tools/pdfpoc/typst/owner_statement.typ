// Owner statement (relevé de compte propriétaire), Typst port of the agency
// "owner_statement_modern" layout: owner card, collections per site, recap,
// expenses, general summary, remittance, signatures and stamp. EN/FR labels.
#import "maagi.typ": *

#let input = load()
#let d = input.data
#let b = input.branding
#let ag = opt(input, "agency")
#let lang = opt(input, "language", default: "fr")
#let primary = brand-color(b)

#let t = translator((
  badge: (fr: "Relevé de compte", en: "Owner statement"),
  dated: (fr: "le", en: ""),
  owner: (fr: "Propriétaire", en: "Owner"),
  name: (fr: "Nom", en: "Name"),
  code: (fr: "Code", en: "Code"),
  phone: (fr: "Téléphone", en: "Phone"),
  email: (fr: "Email", en: "Email"),
  properties: (fr: "Nombre de biens", en: "Properties"),
  collections: (fr: "Encaissements", en: "Collections"),
  c-name: (fr: "Nom & prénoms", en: "Tenant"),
  c-rent: (fr: "Loyer mensuel", en: "Monthly rent"),
  c-arrears: (fr: "Arriérés", en: "Arrears"),
  c-due: (fr: "Loyer dû", en: "Rent due"),
  c-recovered: (fr: "Recouvré", en: "Collected"),
  c-months: (fr: "Mois", en: "Months"),
  c-commission: (fr: "Commission", en: "Commission"),
  c-unpaid: (fr: "Impayés", en: "Unpaid"),
  total: (fr: "Total", en: "Total"),
  recap: (fr: "Récapitulatif encaissements", en: "Collections summary"),
  r-site: (fr: "Site", en: "Site"),
  r-rents: (fr: "Loyers mensuels", en: "Monthly rents"),
  r-recovered: (fr: "Loyers recouvrés", en: "Rents collected"),
  r-deposit: (fr: "Caution", en: "Deposit"),
  r-collected: (fr: "Total encaissé", en: "Total collected"),
  r-unpaid: (fr: "Total impayés", en: "Total unpaid"),
  expenses: (fr: "Dépenses", en: "Expenses"),
  e-date: (fr: "Date", en: "Date"),
  e-label: (fr: "Libellés", en: "Description"),
  e-amount: (fr: "Montant", en: "Amount"),
  e-total: (fr: "Total dépenses", en: "Total expenses"),
  deductions: (fr: "Déductions", en: "Deductions"),
  d-type: (fr: "Nature", en: "Type"),
  d-total: (fr: "Total déductions", en: "Total deductions"),
  commission: (fr: "Commission d'agence", en: "Agency commission"),
  advance_recovery: (fr: "Remboursement d'avance", en: "Advance repayment"),
  paid_on_owner_behalf: (fr: "Payé pour le propriétaire", en: "Paid for the owner"),
  renter_refund: (fr: "Remboursement locataire", en: "Refund to a tenant"),
  reserve_held: (fr: "Provision retenue", en: "Reserve held"),
  rent_received_by_owner: (fr: "Loyer perçu par le propriétaire", en: "Rent the owner collected"),
  s-deductions: (fr: "Total déductions", en: "Total deductions"),
  summary: (fr: "Récapitulatif général", en: "Summary"),
  s-previous: (fr: "Solde antérieur", en: "Previous balance"),
  s-rents: (fr: "Total loyers recouvrés", en: "Total rents collected"),
  s-deposits: (fr: "Total cautions", en: "Total deposits"),
  s-expenses: (fr: "Total dépenses", en: "Total expenses"),
  s-commission: (fr: "Commission agence", en: "Agency commission"),
  s-remit: (fr: "Solde à reverser", en: "Balance to pay out"),
  remittance: (fr: "Reversement de solde", en: "Payout"),
  m-method: (fr: "Mode de reversement", en: "Method"),
  m-amount: (fr: "Montant reversé", en: "Amount paid out"),
  m-bank: (fr: "Banque", en: "Bank"),
  m-ref: (fr: "Références", en: "Reference"),
  m-date: (fr: "Date de dépôt", en: "Date"),
  manager: (fr: "Le Gérant", en: "The Manager"),
  landlord: (fr: "Le Propriétaire", en: "The Owner"),
  hq: (fr: "Siège social", en: "Registered office"),
  std: (fr: "Std", en: "Tel"),
), lang)

#set document(title: t("badge") + " " + d.owner.name)
#set text(font: "Open Sans", size: px(10), fill: rgb("#2d3748"), lang: lang,
  top-edge: "ascender", bottom-edge: "descender")
#set par(leading: 0.4em)
#set page(
  paper: paper-of(input),
  margin: (top: px(6 + 24), bottom: px(100), x: px(32)),
  background: {
    place(top, rect(width: 100%, height: px(6), fill: primary))
    place(bottom, agency-footer(b, primary, t, agency: ag))
  },
  // From page 2: a running header with the owner and the period.
  header: context if here().page() > 1 {
    set text(size: px(8), fill: slate.s400)
    grid(columns: (1fr, auto), [#b.company_name — #t("badge")], [#d.owner.name · #d.period])
  },
)

#let upper-label(body, size: px(9), fill: slate.s400, tracking: 1pt) = text(
  size: size, weight: "bold", fill: fill, tracking: tracking, upper(body))

#let section(title) = block(above: px(18), below: px(10), sticky: true,
  box(stroke: (bottom: px(2) + primary), inset: (bottom: px(4)),
    upper-label(title, size: px(11), fill: primary, tracking: 0.8pt)))

#let kv-rows(rows, label-fill: slate.s500, value-fill: slate.s800, size: px(11)) = grid(
  columns: (1fr, auto), row-gutter: px(5),
  ..rows.map(((k, v)) => (text(size: size, fill: label-fill, k),
    align(right, text(size: size, weight: "semibold", fill: value-fill, v)))).flatten(),
)

// 1. Header
#grid(
  columns: (1fr, auto),
  align: (left + top, right + top),
  {
    if truthy(opt(b, "logo")) { image(b.logo, height: px(48)) }
    else { text(size: px(17), weight: "bold", fill: primary, b.company_name) }
    if truthy(opt(b, "company_tagline")) {
      v(px(2), weak: true)
      text(size: px(9), fill: slate.s400, b.company_tagline)
    }
  },
  {
    box(fill: primary, radius: px(3), inset: (x: px(14), y: px(4)),
      text(size: px(9), weight: "bold", fill: white, tracking: 1.5pt, upper(t("badge"))))
    v(px(6), weak: true)
    text(size: px(13), weight: "bold", fill: slate.s800, d.period)
    v(px(2), weak: true)
    let city = if truthy(opt(d, "city")) { d.city } else { "Abidjan" }
    text(size: px(10), fill: slate.s500)[#city, #t("dated") #d.statementDate]
  },
)
#v(px(14))
#line(length: 100%, stroke: px(1) + slate.s200)
#v(px(14))

// 2. Owner card
#let o = d.owner
#block(width: 100%, fill: slate.s50, stroke: px(1) + slate.s200, radius: px(6),
  inset: (x: px(18), y: px(14)), {
    upper-label(t("owner"))
    v(px(8), weak: true)
    kv-rows((
      (t("name"), o.name),
      (t("code"), o.code),
      ..if truthy(opt(o, "phone")) { ((t("phone"), o.phone),) } else { () },
      ..if truthy(opt(o, "email")) { ((t("email"), o.email),) } else { () },
      (t("properties"), str(o.propertyCount)),
    ))
  })

// 3. Collections per site
#section(t("collections"))
#let th(body, right: false) = align(if right { end } else { start },
  text(size: px(8), weight: "semibold", fill: slate.s500, tracking: 0.5pt, upper(body)))
#for site in d.sites {
  block(breakable: false, below: px(10), {
    block(width: 100%, fill: primary, radius: (top: px(4)), inset: (x: px(12), y: px(5)), below: 0pt,
      text(size: px(10), weight: "bold", fill: white, site.name))
    block(width: 100%, stroke: px(1) + slate.s200, radius: (bottom: px(6)), clip: true, above: 0pt,
      table(
        columns: (4%, 1fr, 10%, 10%, 10%, 11%, 7%, 12%, 11%),
        align: (x, y) => if x == 0 or x == 6 { center } else if x == 1 { left } else { right },
        inset: (x: px(6), y: px(4)),
        fill: (x, y) => if y == 0 { slate.s100 } else if y == site.tenants.len() + 1 { slate.s50 },
        stroke: (x, y) => if y == 0 { (bottom: px(1) + slate.s200) }
          else if y == site.tenants.len() { (bottom: px(2) + slate.s200) }
          else if y < site.tenants.len() { (bottom: px(1) + slate.s100) },
        table.header(th("#"), th(t("c-name")), th(t("c-rent"), right: true), th(t("c-arrears"), right: true),
          th(t("c-due"), right: true), th(t("c-recovered"), right: true), th(t("c-months")),
          th(t("c-commission"), right: true), th(t("c-unpaid"), right: true)),
        ..site.tenants.map(r => (str(r.number), r.name, r.monthlyRent_fmt, r.arrears_fmt, r.rentDue_fmt,
          r.amountRecovered_fmt, str(r.monthsRecovered), r.agencyCommission_fmt, r.unpaidAmount_fmt)
          .map(c => text(size: px(9), fill: rgb("#334155"), c))).flatten(),
        table.cell(colspan: 2, text(size: px(9.5), weight: "bold", upper(t("total")))),
        ..(site.totalMonthlyRent_fmt, site.totalArrears_fmt, site.totalRentDue_fmt, site.totalRecovered_fmt, "—",
          site.totalCommission_fmt, site.totalUnpaid_fmt).map(c => text(size: px(9.5), weight: "bold", fill: slate.s800, c)),
      ))
  })
}

// 4. Collections summary
#section(t("recap"))
#let wh(body, right: false) = align(if right { end } else { start },
  text(size: px(8.5), weight: "semibold", fill: white, tracking: 0.6pt, upper(body)))
#card(table(
  columns: (1fr, auto, auto, auto, auto, auto),
  align: (x, y) => if x == 0 { left } else { right },
  inset: (x: px(10), y: px(6)),
  fill: (x, y) => if y == 0 { primary } else if y == d.recap.len() + 1 { slate.s50 },
  stroke: (x, y) => if y > 0 and y < d.recap.len() { (bottom: px(1) + slate.s100) } else if y == d.recap.len() { (bottom: px(2) + slate.s200) },
  table.header(wh(t("r-site")), wh(t("r-rents"), right: true), wh(t("r-recovered"), right: true),
    wh(t("r-deposit"), right: true), wh(t("r-collected"), right: true), wh(t("r-unpaid"), right: true)),
  ..d.recap.map(r => (r.site, r.monthlyRents_fmt, r.rentsRecovered_fmt, r.deposit_fmt, r.totalCollected_fmt, r.totalUnpaid_fmt)).flatten(),
  ..(upper(t("total")), d.recapTotalMonthlyRents_fmt, d.recapTotalRecovered_fmt, d.recapTotalDeposit_fmt,
    d.recapTotalCollected_fmt, d.recapTotalUnpaid_fmt).map(c => text(weight: "bold", c)),
))

// 5. Expenses
#section(t("expenses"))
#card(table(
  columns: (15%, 1fr, 20%),
  align: (x, y) => if x == 2 { right } else { left },
  inset: (x: px(10), y: px(6)),
  fill: (x, y) => if y == 0 { slate.s100 } else if y == d.expenses.len() + 1 { slate.s50 },
  stroke: (x, y) => if y < d.expenses.len() { (bottom: px(1) + slate.s100) } else if y == d.expenses.len() { (bottom: px(2) + slate.s200) },
  table.header(th(t("e-date")), th(t("e-label")), th(t("e-amount"), right: true)),
  ..d.expenses.map(e => (e.date, e.description, e.amount_fmt)).flatten(),
  table.cell(colspan: 2, text(weight: "bold", upper(t("e-total")))), text(weight: "bold", d.totalExpenses_fmt),
))

// 5b. Deductions: what the agency keeps back from the owner's share other
// than property expenses (commission, advance repayments, amounts paid for the
// owner...). Only when the data lists them; otherwise the commission stays a
// line of the summary, as before.
#let deductions = opt(d, "deductions")
#if deductions != none { block(breakable: false, {
  section(t("deductions"))
  card(table(
    columns: (15%, 1fr, 24%, 18%),
    align: (x, y) => if x == 3 { right } else { left },
    inset: (x: px(10), y: px(6)),
    fill: (x, y) => if y == 0 { slate.s100 } else if y == deductions.len() + 1 { slate.s50 },
    stroke: (x, y) => if y < deductions.len() { (bottom: px(1) + slate.s100) } else if y == deductions.len() { (bottom: px(2) + slate.s200) },
    table.header(th(t("e-date")), th(t("e-label")), th(t("d-type")), th(t("e-amount"), right: true)),
    ..deductions.map(x => (
      if truthy(opt(x, "date")) { x.date } else { "—" },
      x.label,
      text(size: px(9), fill: slate.s500, t(x.type)),
      x.amount_fmt,
    )).flatten(),
    table.cell(colspan: 3, text(weight: "bold", upper(t("d-total")))), text(weight: "bold", d.totalDeductions_fmt),
  ))
}) }

// 6. General summary and 7. payout, kept together with the signatures
#section(t("summary"))
#block(breakable: false, {
  block(width: 60%, fill: slate.s50, stroke: px(1) + slate.s200, radius: px(6), inset: (x: px(18), y: px(14)), {
    kv-rows((
      (t("s-previous"), d.previousBalance_fmt),
      (t("s-rents"), d.totalRentsCollected_fmt),
      ..if truthy(opt(d, "totalDeposits")) { ((t("s-deposits"), d.totalDeposits_fmt),) } else { () },
      ..if deductions != none {
        ((t("s-expenses"), [− #d.totalExpenses_fmt]), (t("s-deductions"), [− #d.totalDeductions_fmt]))
      } else {
        ((t("s-expenses"), d.totalExpenses_fmt), (t("s-commission"), d.totalCommission_fmt))
      },
    ), size: px(10.5))
    v(px(8))
    line(length: 100%, stroke: px(2) + primary)
    v(px(6))
    grid(columns: (1fr, auto), align: (left + horizon, right + horizon),
      text(size: px(11), weight: "bold", fill: slate.s800, t("s-remit")),
      box(fill: primary, radius: px(4), inset: (x: px(12), y: px(5)),
        text(size: px(12), weight: "bold", fill: white, d.balanceToRemit_fmt)))
  })
  let r = opt(d, "remittance")
  if truthy(r) {
    v(px(12))
    block(width: 60%, fill: rgb("#fffbeb"), stroke: px(1) + rgb("#fde68a"), radius: px(6),
      inset: (x: px(18), y: px(12)), {
        upper-label(t("remittance"), fill: rgb("#92400e"))
        v(px(8), weak: true)
        kv-rows((
          (t("m-method"), r.method),
          (t("m-amount"), r.amount_fmt),
          ..if truthy(opt(r, "bank")) { ((t("m-bank"), r.bank),) } else { () },
          ..if truthy(opt(r, "reference")) { ((t("m-ref"), r.reference),) } else { () },
          ..if truthy(opt(r, "date")) { ((t("m-date"), r.date),) } else { () },
        ), label-fill: rgb("#92400e"), value-fill: rgb("#78350f"), size: px(10))
      })
  }
  // 8. Signatures
  v(px(36))
  grid(columns: (1fr, 1fr), column-gutter: px(60),
    ..(t("manager"), t("landlord")).map(l => align(center, {
      if l == t("manager") { place(center + top, dy: px(-44), stamp(b)) }
      v(px(40))
      line(length: 70%, stroke: px(1) + slate.s300)
      v(px(4), weak: true)
      upper-label(l, size: px(9), fill: slate.s400)
    })))
})
