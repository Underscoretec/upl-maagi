// Shared helpers for the platform Typst templates (PoC).
// Data arrives as JSON in sys.inputs.data: { language, page_size, branding, data }.
// Amounts and dates are already formatted by the Go helpers (fields *_fmt).

#let load() = json(bytes(sys.inputs.at("data", default: "{}")))

// px values of the HTML templates, so the ports keep the same proportions.
#let px(n) = n * 0.75pt

#let opt(d, key, default: none) = if type(d) == dictionary { d.at(key, default: default) } else { default }

// Truthy like Handlebars {{#if}}: none, false, 0, "" and empty arrays are false.
#let truthy(v) = v != none and v != false and v != 0 and v != "" and v != () and v != (:)

#let brand-color(b, key: "primary_color", fallback: "#2563eb") = {
  let v = opt(b, key)
  if truthy(v) { rgb(v) } else { rgb(fallback) }
}

// Labels: a dictionary of { key: (fr: "...", en: "...") }; French is the fallback.
#let translator(labels, lang) = key => {
  let entry = labels.at(key)
  entry.at(lang, default: entry.at("fr"))
}

#let paper-of(input) = lower(opt(input, "page_size", default: "A4"))

#let slate = (
  s50: rgb("#f8fafc"), s100: rgb("#f1f5f9"), s200: rgb("#e2e8f0"), s300: rgb("#cbd5e1"),
  s400: rgb("#94a3b8"), s500: rgb("#64748b"), s600: rgb("#475569"), s800: rgb("#1e293b"),
)

// Agency footer as in the HTML templates: footer text, name, the legal line
// (agency.legal.line: legal form, capital, registration and tax numbers),
// address, phone, website.
#let agency-footer(b, primary, t, agency: none) = block(
  width: 100%, fill: slate.s50, stroke: (top: px(2) + primary),
  inset: (x: px(36), y: px(10)),
  align(center, text(size: px(8), fill: slate.s400, {
    set par(leading: 0.5em, spacing: 0.4em)
    if truthy(opt(b, "footer_text")) [#b.footer_text \ ]
    [#b.company_name]
    let legal-line = opt(opt(agency, "legal"), "line")
    if truthy(legal-line) [ \ #legal-line]
    if truthy(opt(b, "company_address")) [ \ #t("hq") : #b.company_address]
    if truthy(opt(b, "company_phone")) [ \ #t("std") : #b.company_phone]
    if truthy(opt(b, "company_website")) [ \ #b.company_website]
  })),
)

// Where to pay: the agency's collection accounts shown on documents
// (agency.collection.accounts) and the reference to quote, as in the HTML
// templates. Nothing when the agency has recorded no account.
#let payment-details(agency, reference: none, lang: "fr") = {
  let accounts = opt(opt(agency, "collection"), "accounts", default: ())
  // The holder is printed only when it is not the agency itself.
  let own-name = lower(str(opt(agency, "name", default: "")))
  let holder(a) = {
    let n = opt(a, "account_name")
    if truthy(n) and lower(n) != own-name { n } else { none }
  }
  if truthy(accounts) {
    block(width: 100%, inset: (x: px(12), y: px(6)), radius: px(6), stroke: px(1) + rgb("#d9dee5"), {
      set text(size: px(9.5))
      set par(leading: 0.4em, spacing: 0.4em)
      strong(if lang == "en" [How to pay] else [Modalités de règlement])
      if truthy(reference) {
        parbreak()
        if lang == "en" [Reference to quote with your payment] else [Référence à indiquer lors du paiement]
        [ : *#reference*]
      }
      for a in accounts {
        parbreak()
        if opt(a, "kind") == "mobile_money" {
          [*#opt(a, "label")* : #opt(a, "phone")]
          if holder(a) != none [ (#holder(a))]
        } else {
          strong(if truthy(opt(a, "bank_name")) { a.bank_name } else { opt(a, "label") })
          if holder(a) != none [ — #holder(a)]
          [ — ]
          if truthy(opt(a, "rib")) [RIB #a.rib] else [#opt(a, "account_number", default: "")]
          if truthy(opt(a, "iban")) [ · IBAN #a.iban]
          if truthy(opt(a, "swift_code")) [ · BIC #a.swift_code]
        }
      }
    })
  }
}

// Rounded box with a border, clipping its content (tables with rounded corners).
#let card(body, fill: none, width: 100%) = block(
  width: width, radius: px(6), stroke: px(1) + slate.s200, clip: true, fill: fill, body,
)

// Company stamp (cachet) when the agency has one, turned slightly like a stamp
// applied by hand; nothing otherwise. Place it over a signature.
#let stamp(b, size: px(90)) = if truthy(opt(b, "stamp")) {
  rotate(-12deg, reflow: false, image(b.stamp, width: size))
}

// A value, or a dotted blank to fill in by hand when the data has none.
#let fill-in(v, width: 32mm) = if truthy(v) { v } else { box(width: width, repeat[.]) }
