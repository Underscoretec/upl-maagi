// Lease renewal (renouvellement de bail), from the agency's renewal deed: the
// parties, a reminder of the original lease and its rent changes, then four
// articles (renewal, rent, registration and fees, general provisions).
// Article 2 follows the data: a rent change at renewal, an earlier revision
// still in force, or an unchanged rent.
#import "maagi.typ": *
#import "contract.typ": *

#let input = load()
#let d = input.data
#let b = input.branding
#let primary = brand-color(b, fallback: "#1e3a5f")
#let ag = d.agency
#let og = d.original
#let rn = d.renewal
#let fees = d.fees
#let usage = opt(d, "usage", default: "professionnel")
#let cur = opt(d, "currency", default: "Francs CFA")
#let revisions = opt(d, "revisions", default: ())
#let art(title, body) = article(title, primary, body)
#let money(words, amount) = [#words (#amount) #cur]
#let renewal-term = term(opt(rn, "startDate"), opt(rn, "durationMonths"),
  endDate: opt(rn, "endDate"), durationText: opt(rn, "duration"))
#let title = "Renouvellement de bail à usage " + usage

#show: contract.with(b, code: opt(rn, "contractCode", default: ""), title: title, paper: paper-of(input))

#title-block(b, ag, title, primary)

*Les soussignés :*

#agency-party(ag, d.owner)

Désignée dans tout ce qui va suivre « LE BAILLEUR » ou « L'AGENCE »,
#part[D'UNE PART ;]

Et

#tenant-party(d.tenant)

Désigné(e) dans tout ce qui va suivre « LE PRENEUR »,
#part[D'AUTRE PART ;]

« LE BAILLEUR » et « LE PRENEUR », communément dénommés dans ce qui va suivre « LES PARTIES » ;

Lesquelles, préalablement au renouvellement du bail objet des présentes, ont rappelé ce qui suit :

#titre("Rappel", primary)

Que, selon bail enregistré à #og.registeredAt le #og.registrationDate, registre n° #og.registre, folio #og.folio,
bordereau #og.bordereau, le BAILLEUR a donné à bail à usage #usage au PRENEUR, qui a accepté, #og.premises, sis à
#og.location, amplement désigné à l'acte susvisé ;

Que cette location a été consentie pour une durée de #og.duration #og.renewalClause, moyennant un loyer mensuel de
#money(og.rentWords, og.rent) ;

#for (i, r) in revisions.enumerate() [
  Que, suivant augmentation de loyer ayant pris effet le #r.effectiveDate, le loyer est passé de
  #money(r.fromWords, r.from) à #money(r.toWords, r.to)#if i == revisions.len() - 1 [, en vigueur à ce jour] ;

]

Ce rappel effectué, les PARTIES procèdent par les présentes au renouvellement dudit bail.

#titre("Renouvellement du bail", primary)

#art("Renouvellement")[
  Les PARTIES conviennent de procéder au renouvellement du bail relaté à l'exposé qui précède, pour une nouvelle
  période #de(renewal-term.duration), qui prend effet le #renewal-term.start pour se terminer le #renewal-term.end.
]

#let current = if revisions.len() > 0 { revisions.last() } else { none }
#if truthy(opt(rn, "newRent")) {
  art("Révision du loyer")[
    À compter du #renewal-term.start, le loyer mensuel est porté de
    #if current != none { money(current.toWords, current.to) } else { money(og.rentWords, og.rent) }
    à *#money(rn.newRentWords, rn.newRent)*, charges locatives non comprises.
  ]
} else if current != none {
  art("Révision du loyer")[
    Depuis le #current.effectiveDate, le loyer est passé de #money(current.fromWords, current.from) à
    *#money(current.toWords, current.to)*, en vigueur à ce jour.
  ]
} else {
  art("Loyer")[
    Le loyer mensuel reste fixé à *#money(og.rentWords, og.rent)*.
  ]
}

#art("Enregistrement et frais")[
  L'enregistrement du présent avenant est requis pour #fees.registrationPeriod, aux frais du PRENEUR.

  Les PARTIES conviennent que le BAILLEUR sera chargé d'accomplir tous les actes, déclarations et paiements
  ultérieurs relatifs à l'enregistrement du renouvellement du bail. Tous les frais, droits et honoraires du présent
  renouvellement seront à la charge du PRENEUR, à savoir :

  - DROITS D'ENREGISTREMENT = loyer annuel × #fees.registrationRate (+ frais de timbres) ;
  - HONORAIRES DE RENOUVELLEMENT = loyer annuel × #fees.renewalFeeRate.

  Toutes amendes ou doubles droits resteront à la charge du PRENEUR, sauf cas de négligence de l'AGENCE.
]

#block(breakable: false)[
#art("Dispositions générales")[
  Les PARTIES conviennent que le présent avenant sera annexé au contrat de bail initial et aux précédents avenants
  qu'il complète. Toutes les dispositions du bail initial restent inchangées, à l'exception de la date de prorogation
  du bail et du loyer, tels qu'indiqués aux articles 1 et 2 ci-dessus. Sont sujettes à modification les clauses du
  bail initial contraires aux lois subséquentes ayant un caractère d'ordre public entrées en vigueur en Côte
  d'Ivoire.
]

#execution(b, d.execution, intro: "Fait et passé")
]
