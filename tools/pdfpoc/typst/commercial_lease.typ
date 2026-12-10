// Commercial lease (bail à usage professionnel), from the agency's model
// contract: parties, 25 articles in three titles under the OHADA Uniform Act
// on General Commercial Law, and the signatures. Missing values print as
// dotted blanks, so the same template prints the blank model contract.
#import "maagi.typ": *
#import "contract.typ": *

#let input = load()
#let d = input.data
#let b = input.branding
#let primary = brand-color(b, fallback: "#1e3a5f")
#let ag = d.agency
#let tn = d.tenant
#let pr = d.property
#let L = d.lease
#let pay = opt(d, "payment", default: (:))
#let bank = opt(pay, "bank", default: (:))
#let dep = d.deposit
#let adv = opt(d, "advance")
#let fees = d.fees
#let cur = opt(L, "currency", default: "Francs CFA")
// Article 4: start date (ISO) and length in months; end date and duration
// follow. Text dates (startDate/endDate/duration) still print as given.
#let lease-term = term(opt(L, "startDate"), opt(L, "durationMonths"),
  endDate: opt(L, "endDate"), durationText: opt(L, "duration"))
#let art(title, body) = article(title, primary, body)

#show: contract.with(b, code: opt(L, "contractCode", default: ""), title: "Bail à usage professionnel", paper: paper-of(input))

#title-block(b, ag, "Bail à usage professionnel", primary)

*ENTRE LES SOUSSIGNÉS :*

#agency-party(ag, d.owner)

Ci-après désignée « LE BAILLEUR »,
#part[D'UNE PART ;]

Et

#tenant-party(tn)

Désigné(e) dans tout ce qui va suivre « LE PRENEUR » ou « LE LOCATAIRE »,
#part[D'AUTRE PART ;]

« LE BAILLEUR » et « LE PRENEUR », communément dénommés dans ce qui va suivre « LES PARTIES ».

#titre("Il a été convenu et arrêté ce qui suit :", primary)

Par les présentes et conformément à la réglementation en vigueur, notamment les dispositions de l'Acte Uniforme
révisé de l'OHADA (Organisation pour l'Harmonisation en Afrique du Droit des Affaires) portant sur le Droit
Commercial Général en ses articles 101 et suivants :

#art("Bail")[
  Le BAILLEUR donne à bail à usage professionnel au PRENEUR, qui accepte, pour la durée, sous les charges et
  conditions et moyennant le loyer ci-après indiqués, les locaux dont la désignation suit.
]

#art("Désignation")[
  #fill-in(opt(pr, "premises"), width: 60mm), sis à #fill-in(opt(pr, "location")), comprenant :
  #list(..opt(pr, "composition", default: ("",)).map(c => fill-in(c, width: 80mm)))

  Il est à noter que les locaux loués sont livrés nus, avec les installations de plomberie, d'électricité, de
  menuiserie et de ferronnerie, le tout en bon état de fonctionnement sous réserve des constatations consignées
  dans l'état des lieux contradictoire d'entrée, établi et signé par les deux Parties et annexé au présent contrat
  de bail. Le PRENEUR supportera les coûts des mutations d'eau et d'électricité. Il effectuera lui-même les
  démarches pour ces mutations et en fournira les justificatifs au BAILLEUR sept (07) jours après l'état des lieux
  d'entrée.
]

#art("État des lieux")[
  En s'engageant par les présentes, le PRENEUR déclare avoir vu, visité et parfaitement connu les locaux loués,
  qu'il consent à occuper dans leur état actuel suivant l'état des lieux contradictoire dressé et signé entre LES
  PARTIES, à la date du #fill-in(opt(L, "inspectionDate"), width: 40mm).

  Le PRENEUR disposera d'un délai de huit (08) jours à compter de la date de remise des clés pour faire parvenir
  au BAILLEUR, par lettre remise contre décharge, ses observations ou réserves éventuelles sur l'état des lieux
  loués. Passé ce délai, plus aucune réclamation ne sera recevable et les lieux seront considérés comme ayant été
  livrés en parfait état de réparations de toute espèce.

  En cours de bail, le BAILLEUR pourra demander à effectuer contradictoirement avec le PRENEUR un état des lieux
  intermédiaire, afin de s'assurer que ce dernier jouit des lieux en bon père de famille. Le cas échéant, le
  BAILLEUR pourra mettre le PRENEUR en demeure de procéder aux réparations devenues urgentes par son fait ou celui
  des occupants de son chef.

  Un (01) mois au moins avant l'expiration du bail, un pré-état des lieux sera dressé pour établir un état des
  réparations incombant au PRENEUR. À l'expiration du bail, le PRENEUR rendra les lieux loués tels qu'il les aura
  reçus lors de l'entrée en jouissance. Il veillera à la remise des lieux dans leur état primitif (agencement,
  enduit, peinture intérieure, etc.).
]

#titre("Titre I – Clauses et conditions particulières", primary)

#art("Durée et renouvellement du bail")[
  Le présent bail est consenti et accepté pour une durée #de(lease-term.duration) renouvelable, qui court
  à compter du #fill-in(lease-term.start, width: 30mm) pour se terminer le #fill-in(lease-term.end, width: 30mm).

  Il est expressément convenu que la première année du contrat reste ferme. Toutefois, après six (06) mois
  d'occupation et avant le terme de la première année, le PRENEUR pourra solliciter la résiliation anticipée du
  bail pour un motif légitime et sérieux, dûment justifié (cessation définitive, liquidation judiciaire, force
  majeure, etc.). En cas d'accord écrit du BAILLEUR, cette résiliation sera effective sous réserve du respect d'un
  préavis de trois (03) mois. Le loyer restera dû jusqu'au terme de ce préavis, sauf en cas de relocation effective
  des locaux avant cette date. Cette rupture entraînera en outre le versement d'une indemnité forfaitaire d'un (01)
  mois de loyer.

  Au terme de deux années de location, le droit au renouvellement du bail sera envisagé si le PRENEUR en fait la
  demande expresse au BAILLEUR. Le PRENEUR qui désire faire usage de ce droit doit formuler sa demande au BAILLEUR
  au plus tard trois (03) mois avant la date d'expiration du bail, à peine de déchéance. La demande de
  renouvellement doit, en outre, être faite par acte extrajudiciaire ou notifiée par courrier au porteur contre
  décharge.

  Le BAILLEUR est tenu de faire connaître sa réponse au PRENEUR au plus tard un (01) mois avant l'expiration du
  bail, faute de quoi il est réputé avoir accepté le renouvellement sollicité. La PARTIE qui voudra résilier le
  contrat devra donner à l'autre un préavis, au plus tard trois (03) mois avant la date d'échéance du bail ou de son
  renouvellement, par acte extrajudiciaire ou courrier au porteur contre décharge. Les loyers restent dus pendant la
  période de préavis jusqu'au terme du bail. En cas de non-respect du délai de préavis, le BAILLEUR aura droit à une
  indemnité égale à un (01) mois de loyer, sans préjudice de tous dommages et intérêts.
]

#art("Loyer")[
  Le présent bail est consenti et accepté moyennant un loyer mensuel de
  *#upper(fill-in(opt(L, "rentWords"), width: 40mm)) (#fill-in(opt(L, "rent"), width: 20mm)) #cur*, charges
  locatives non comprises.

  Il est convenu entre les PARTIES que le loyer est payable par mois et d'avance, au plus tard le
  #fill-in(opt(L, "dueDay"), width: 8mm) du mois en cours. Le paiement peut être effectué en espèces dans les locaux
  de #fill-in(opt(pay, "cashAt"), width: 40mm) ; par chèque libellé à l'ordre de
  « #fill-in(opt(pay, "chequePayee"), width: 35mm) » à déposer dans les locaux de l'Agence ; par Mobile Money sur le
  numéro #fill-in(opt(pay, "mobileMoney"), width: 30mm) ; ou encore par virement ou versement sur le compte bancaire
  de #fill-in(opt(bank, "holder"), width: 35mm), domicilié à #fill-in(opt(bank, "name"), width: 25mm)
  #if truthy(opt(bank, "branch")) [(#bank.branch)], ci-dessous :

  #align(center, block(width: 90%, card(table(
    columns: (1fr, 1fr, 1.6fr, 0.7fr),
    align: center + horizon,
    inset: (x: px(8), y: px(6)),
    stroke: (x, y) => (left: if x > 0 { px(1) + slate.s200 }, bottom: if y == 0 { px(1) + slate.s200 }),
    fill: (x, y) => if y == 0 { slate.s50 },
    ..("Code banque", "Code guichet", "Numéro de compte", "Clé RIB").map(h => text(size: px(9), weight: "bold", fill: slate.s600, h)),
    ..("bankCode", "branchCode", "accountNumber", "ribKey").map(k => text(size: px(10), tracking: 0.5pt,
      fill-in(opt(bank, k), width: 18mm))),
  ))))

  Passé le #fill-in(opt(L, "dueDay"), width: 8mm) du mois, le PRENEUR devra s'acquitter du loyer exclusivement en
  espèces sur le compte bancaire de l'Agence ci-dessus indiqué et sera assujetti à des pénalités pour retard de
  paiement, fixées à #fill-in(opt(L, "penaltyRate"), width: 30mm) du montant des loyers impayés. En cas de paiement
  par chèque, le loyer ne sera considéré comme réglé qu'après encaissement.

  En cas de chèque impayé, le PRENEUR sera tenu de payer #fill-in(opt(L, "bouncedChequeFee"), width: 20mm) pour les
  frais de recouvrement dudit chèque. Le loyer est portable et non quérable, payé contre une quittance numérotée
  délivrée immédiatement par l'AGENCE. Tout mois entamé est entièrement dû. Le PRENEUR devra donc s'acquitter de
  tous les loyers qui courront depuis le préavis de fin de bail jusqu'à la restitution des clés en fin de bail.
]

#art("Révision du loyer")[
  Les PARTIES conviennent que le loyer pourra être révisé tous les #fill-in(opt(L, "revisionPeriod"), width: 20mm).
  À défaut d'accord entre les PARTIES, le nouveau montant du loyer prendra en compte le taux de référence des loyers
  fixé annuellement par la Chambre du Droit des Affaires et de l'Immobilier (C.DA.IM).
]

#art("Clause résolutoire")[
  À défaut de paiement d'un seul terme de loyer ou de charges à son échéance, et en cas de non-respect par le
  PRENEUR de ses obligations contractuelles, le présent contrat de bail sera résilié de plein droit, sans formalités
  judiciaires, un mois après une mise en demeure adressée par lettre recommandée avec accusé de réception ou par
  lettre portée contre décharge au domicile élu de la partie défaillante. Si la partie défaillante ne reprend pas
  l'exécution de ses obligations à l'expiration de la mise en demeure, quelle que soit la cause de cette carence et
  nonobstant toutes consignations ultérieures, le contrat de bail sera résolu de plein droit, le tout sans préjudice
  de tous dommages et intérêts que la partie qui invoque l'inexécution pourrait réclamer à la partie défaillante.

  Une fois le bénéfice de la clause résolutoire acquis au BAILLEUR, le PRENEUR devra libérer immédiatement les
  lieux ; s'il s'y refuse, le BAILLEUR pourra saisir la juridiction compétente pour faire constater la résiliation
  du bail et procéder à son expulsion sur simple ordonnance de référé, le tout sans préjudice de tous dommages et
  intérêts. Tous frais et honoraires engagés à cet effet seront supportés par le PRENEUR qui s'y oblige.

  Le PRENEUR certifie que les informations fournies en vue de la conclusion du présent contrat sont sincères. Toute
  fausse déclaration ou dissimulation intentionnelle du PRENEUR est susceptible d'entraîner la résiliation de plein
  droit du présent contrat de bail, à la simple constatation du manquement et sans qu'il soit besoin de recourir à
  la procédure de mise en demeure.
]

#art("Dépôt de garantie")[
  À titre de provision et pour la garantie de l'exécution des clauses du présent contrat, le PRENEUR a versé entre
  les mains du BAILLEUR la somme de *#upper(fill-in(opt(dep, "amountWords"), width: 40mm))
  (#fill-in(opt(dep, "amount"), width: 20mm)) #cur*, représentant #fill-in(opt(dep, "months"), width: 15mm) mois
  de loyer, en guise de dépôt de garantie. Cette somme sera conservée par le BAILLEUR pour le compte du PRENEUR
  durant toute la durée du bail. Elle n'est pas productive d'intérêts.

  En cas de révision du loyer, le dépôt de garantie sera modifié de plein droit dans les mêmes proportions. Le dépôt
  de garantie ne peut ni servir au paiement des loyers en cours de bail, ni dispenser le PRENEUR du règlement des
  derniers mois de loyer et charges en fin de bail, sous peine de poursuites.

  À l'expiration du bail, le dépôt de garantie sera restitué au PRENEUR dans un délai d'un (01) mois, après constat
  de remise des lieux en parfait état locatif et restitution des clés, déduction faite de toutes les sommes dues au
  titre des loyers impayés, des frais de réparations non effectuées et des factures d'eau et d'électricité impayées.
]

#if truthy(adv) {
  art("Loyers d'avance")[
    En outre, le PRENEUR a versé la somme de *#upper(adv.amountWords) (#adv.amount) #cur*, représentant
    #adv.months mois de loyer d'avance.
  ]
}

#titre("Titre II – Charges et conditions générales", primary)

Le présent bail est consenti et accepté sous les charges et conditions ordinaires et de droit en pareille matière,
que le PRENEUR s'oblige à exécuter et accomplir sous peine de tous dommages et intérêts, et même de résiliation
immédiate et de plein droit du présent bail, à savoir :

#art("Usage et destination des lieux")[
  Les lieux loués devront être exclusivement consacrés par le PRENEUR à un usage professionnel, pour servir à titre
  principal de *#fill-in(opt(L, "activity"), width: 50mm)*.

  En cas de changement de l'activité prévue au contrat, le PRENEUR doit obtenir l'accord préalable et exprès du
  BAILLEUR, qui peut s'y opposer pour des motifs sérieux. Le PRENEUR ne pourra, sous aucun prétexte, changer la
  destination des lieux loués sans l'autorisation expresse du BAILLEUR.

  Le PRENEUR fera son affaire personnelle de toutes les conséquences pouvant résulter de l'activité professionnelle
  exercée dans les locaux : sécurité, obtention des autorisations administratives, paiement des taxes et redevances,
  etc. Il devra l'exercer en conformité rigoureuse avec les prescriptions légales et administratives pouvant s'y
  rapporter, et exécuter à ses frais tous travaux qui pourraient être demandés ou imposés par tout service ou
  administration concernés.

  En ce qui concerne les travaux d'aménagement imposés par l'exercice de son activité, le PRENEUR en fera également
  son affaire personnelle, mais ne pourra procéder à aucune démolition de murs, de sols ou de cloisons, ni à aucune
  modification des ouvertures existantes sans l'autorisation expresse et écrite du BAILLEUR.
]

#art("Cession de bail ou sous-location")[
  Toute cession du bail doit être constatée par acte notarié ou sous seing privé, et signifiée au BAILLEUR par acte
  extrajudiciaire ou notifiée par tout autre moyen écrit contenant les mentions prévues à l'article 118 de l'Acte
  Uniforme portant sur le Droit Commercial Général.

  À défaut de signification ou de notification dans les conditions de l'article 118 ci-dessus, la cession est
  inopposable au BAILLEUR. La violation par le PRENEUR des obligations du bail, et notamment le non-paiement du
  loyer, constitue pour le BAILLEUR un motif sérieux et légitime de s'opposer à la cession.

  Toute sous-location ou simple occupation totale ou partielle des lieux par un tiers est rigoureusement interdite,
  à peine de résiliation immédiate du présent contrat à la simple constatation de l'infraction et sans qu'il soit
  besoin de recourir à la procédure de mise en demeure.

  En cas de sous-location préalablement autorisée, l'acte de sous-location doit être porté à la connaissance du
  BAILLEUR par tout moyen écrit ; à défaut, la sous-location lui est inopposable. Lorsque le loyer de la
  sous-location totale ou partielle est supérieur au prix du bail principal, le BAILLEUR a la faculté d'exiger une
  augmentation correspondante du prix du bail principal, augmentation qui, à défaut d'accord entre les PARTIES, est
  fixée soit par la Commission d'Arbitrage de la C.DA.IM, soit par la juridiction compétente statuant à bref délai.
]

#art("Mobilier")[
  Le PRENEUR s'engage à garnir et tenir constamment garnis les lieux loués de meubles, marchandises et objets
  mobiliers lui appartenant personnellement, de valeur et en quantité suffisantes pour garantir au BAILLEUR le
  paiement des loyers et l'exécution de toutes les conditions du bail, au plus tard trois (03) mois après la remise
  des clés.
]

#art("Entretien et réparations")[
  #sub-heading[A. Droits et obligations du PRENEUR]

  Le PRENEUR est tenu d'exploiter les lieux loués en bon père de famille et conformément à la destination prévue au
  bail. Il maintiendra les locaux en bon état de réparations locatives et ne pourra en aucun cas rien faire ni
  laisser faire qui puisse les détériorer. Il supportera toutes les réparations locatives qui deviendraient
  nécessaires par la suite et toutes les dégradations résultant de son fait ou de celui des occupants de son chef.

  Il aura entièrement à sa charge, sans recours contre le BAILLEUR, l'entretien complet de la plomberie, des
  menuiseries, des serrures, de l'électricité, de la climatisation, des aménagements intérieurs, des enduits, des
  sols carrelés, de tous les sanitaires sans exception, ainsi que la réfection des peintures intérieures tous les
  deux (02) ans et en fin de bail.

  Les bris de glaces et les détériorations des fenêtres, des baies vitrées, des châssis naco, des grilles et des
  volets métalliques occasionnés par une mauvaise utilisation du PRENEUR resteront à sa charge ; il en supportera
  les réparations, à l'exception de celles provoquées par les guerres civiles, les émeutes et les tremblements de
  terre. Il est formellement interdit de marcher sur les toits en tôles et tuiles pour poser des antennes de toute
  nature. Le PRENEUR supportera toutes les dégradations dues à la pose d'une antenne résultant de son fait ou de
  celui de son personnel.

  Le PRENEUR ne pourra faire aucune installation électrique, aucun câblage téléphonique ni réseau internet sans
  avoir présenté le schéma de ces installations et obtenu l'accord préalable, exprès et écrit du BAILLEUR.

  Il est expressément entendu que le PRENEUR ne pourra effectuer d'agencement ni percer de trous dans les murs,
  planchers ou plafonds qu'en respectant les règles de l'art, et s'engage à réparer toute détérioration qui en
  résulterait. À défaut d'entretien, le BAILLEUR pourra y faire procéder aux frais du PRENEUR. Le PRENEUR devra
  installer les appareils de climatisation conformément aux règles de l'art, et leurs moteurs à l'extérieur sur des
  socles appropriés, avec des tuyaux d'écoulement de sorte que l'eau ne s'écoule pas sur les murs, balcons,
  terrasses, grilles métalliques, volets roulants, nacos et baies vitrées.

  Le PRENEUR devra aviser le BAILLEUR en temps utile, par lettre remise contre décharge ou par téléphone, des
  grosses réparations qu'il serait nécessaire d'effectuer dans les lieux loués. La vidange des fosses d'aisance est
  à la charge du BAILLEUR.

  Un (01) mois avant l'expiration de la location, le PRENEUR devra faire établir contradictoirement avec le
  BAILLEUR, présent ou dûment appelé, un état des réparations lui incombant. À défaut d'exécution, le PRENEUR devra
  régler le montant desdites réparations sans pouvoir élever la moindre objection. Il est expressément convenu que
  les travaux de réparation à la charge du PRENEUR en cours de bail, comme ceux de remise en état des locaux en fin
  de bail, seront exclusivement confiés aux ouvriers du BAILLEUR, dont les honoraires seront supportés par le
  PRENEUR.

  #sub-heading[B. Droits et obligations du BAILLEUR]

  Le BAILLEUR ne sera tenu d'exécuter au cours du bail que les grosses réparations qui pourraient devenir
  nécessaires, résultant d'un vice de construction, d'une catastrophe ou d'un incident hors du contrôle du PRENEUR,
  toutes autres réparations, quelles qu'elles soient, restant à la charge du PRENEUR.

  Outre les dommages résultant de vices de construction, le BAILLEUR ne sera en aucun cas responsable des dégâts ou
  accidents occasionnés par les fuites d'eau ou de gaz et par l'humidité, et généralement pour tous autres cas de
  force majeure, ainsi que pour tout ce qui pourrait en être la conséquence directe ou indirecte.

  Bien que les réparations intéressant la toiture soient à la charge du BAILLEUR, le PRENEUR devra l'aviser en temps
  utile, par courrier, courriel ou tout autre moyen laissant une trace écrite, des réparations qu'il apparaîtrait
  nécessaire d'y effectuer au cours du bail. En raison du caractère fortuit et de force majeure que revêtent les
  tornades, le BAILLEUR ne pourra en aucune façon être tenu pour responsable des dégâts causés directement ou
  indirectement par la pluie, la rouille, la foudre ou le vent aux meubles meublants et matériels se trouvant dans
  les lieux loués, s'il n'a été mis en demeure depuis huit (08) jours au moins, par courrier, d'effectuer les
  réparations devenues nécessaires.

  Le PRENEUR souffrira les grosses réparations et toutes les transformations nécessaires, ou que le BAILLEUR
  jugerait utile d'effectuer au cours du bail, quelles qu'en soient l'importance et la durée, sans pouvoir réclamer
  aucune indemnité ni diminution ou non-paiement du loyer. Il s'engage à laisser pénétrer dans les lieux loués,
  sur rendez-vous, les ouvriers chargés des travaux relevant du BAILLEUR, chaque fois que celui-ci ou son
  représentant le jugera utile.
]

#art("Dégradations et vols")[
  Le PRENEUR est responsable de toutes dégradations ou vols quelconques qui pourraient être commis par lui ou par des
  tiers dans les locaux loués.
]

#art("Aménagements – transformations – constructions")[
  Le PRENEUR ne pourra faire aucun aménagement, aucune modification ni transformation de l'état ou de la disposition
  des locaux sans l'autorisation préalable, expresse et écrite du BAILLEUR. Pour ce faire, le PRENEUR doit indiquer
  par écrit les travaux qu'il souhaite réaliser et en faire la proposition au BAILLEUR, en joignant le plan ainsi
  que les devis descriptif et estimatif des travaux sollicités.

  Si le PRENEUR méconnaît cette obligation, le BAILLEUR se réserve le droit d'exiger la remise des locaux et
  équipements dans leur état primitif, ou de conserver les transformations effectuées sans que le PRENEUR puisse
  réclamer une indemnité pour les frais engagés.

  À moins que le BAILLEUR ne préfère la remise des lieux par le PRENEUR dans l'état où ils se trouvaient au moment
  de l'entrée en jouissance, tous aménagements, transformations, embellissements ou constructions nouvelles, et
  meubles fixés aux murs, sols ou plafonds appartiendront de plein droit au BAILLEUR à la fin du présent contrat,
  sans aucune indemnité.
]

#art("Règlements urbains")[
  Le PRENEUR satisfera, en lieu et place du BAILLEUR, à toutes les prescriptions de police, de voirie et d'hygiène et
  à tous les règlements administratifs établis ou à établir, de manière que le BAILLEUR ne soit pas inquiété à cet
  égard.
]

#art("Impôts – patentes – taxes – charges diverses")[
  Le PRENEUR acquittera, à partir du jour de son entrée en jouissance et en sus du loyer ci-dessus fixé, toutes
  contributions, taxes et tous impôts pouvant exister ou être établis en raison de son occupation des lieux loués, à
  l'exception des impôts fonciers, qui resteront à la charge du BAILLEUR.

  Le PRENEUR supportera les frais d'abonnement d'eau et d'électricité ainsi que les factures de consommation qui en
  dériveront. Il ne pourra formuler aucune réclamation pour cause d'interruption du service des eaux ou de
  l'électricité, pour quelque cause que ce soit.
]

#art("Assurances")[
  Conformément aux dispositions du Code CIMA, le PRENEUR s'engage, dès la signature du présent bail, à assurer contre
  l'incendie son mobilier et son matériel, ainsi que les risques locatifs, les bris de glaces et le recours des
  voisins, à maintenir cette assurance pendant toute la durée du bail, à en acquitter exactement les primes et
  cotisations annuelles et à en justifier à la première réquisition du BAILLEUR.

  La preuve de la couverture d'assurance du PRENEUR doit être fournie au BAILLEUR dans les quinze (15) jours suivant
  la signature du contrat de bail, et le BAILLEUR se réserve le droit de demander ultérieurement au PRENEUR la preuve
  que la police reste en vigueur. Enfin, le PRENEUR s'engage à prévenir immédiatement le BAILLEUR de tout sinistre,
  sous peine de tous dommages et intérêts pour l'indemniser du préjudice que pourrait lui causer l'inobservation de
  cette clause.
]

#art("Visite des lieux")[
  En cas de mise en vente de l'immeuble ou de relocation du local objet du bail, le PRENEUR devra laisser visiter les
  lieux loués par le BAILLEUR ou par les acquéreurs et locataires éventuels, chaque fois que le BAILLEUR le jugera
  utile, à charge pour lui de prévenir le PRENEUR par lettre ou par téléphone au moins vingt-quatre (24) heures à
  l'avance. En cas de difficulté, les PARTIES conviennent dès à présent de fixer lesdites visites à trois (03) jours
  par semaine, définis de façon consensuelle.

  Dans le cas où, par le fait du PRENEUR, le BAILLEUR n'aurait pu mettre en location ou faire visiter les lieux, en
  faire la livraison à un nouveau locataire ou en reprendre la libre disposition, le BAILLEUR aura droit à une
  indemnité égale à un (01) mois de loyer, sans préjudice de tous dommages et intérêts.
]

#art("Contrôle annuel de l'état d'entretien du bien")[
  Les PARTIES conviennent de procéder chaque année, dans le mois anniversaire du bail, à un contrôle de l'état
  d'entretien du bien loué. Le BAILLEUR devra prévenir le PRENEUR par lettre ou par téléphone au moins trois (03)
  jours à l'avance et convenir avec lui du jour et de l'heure de la visite.
]

#art("Remise des clés")[
  À l'expiration de la location, le PRENEUR devra remettre au BAILLEUR toutes les clés des locaux, en autant
  d'exemplaires qu'il les aura reçues, le jour de l'état des lieux de sortie. Les clés manquantes seront remplacées,
  et les serrures changées si nécessaire, aux frais du PRENEUR.
]

#art("Mention – frais")[
  Mention des présentes est consentie pour avoir lieu partout où besoin sera. Tous les frais, droits et honoraires
  des présentes et de leurs suites seront supportés par le PRENEUR, qui s'y oblige.
]

#titre("Titre III – Enregistrement et règlement des litiges", primary)

#art("Enregistrement")[
  L'enregistrement du présent bail est requis pour chaque année de location, aux frais du PRENEUR. Tous les frais,
  droits de timbre et d'enregistrement et honoraires auxquels pourraient donner lieu le présent acte et ses suites
  seront supportés par le PRENEUR et sont payables d'avance. Les PARTIES conviennent que l'AGENCE sera chargée
  d'accomplir tous les actes, déclarations et paiements relatifs à l'enregistrement du bail, à savoir :

  - DROITS D'ENREGISTREMENT = loyer annuel × #fees.registrationRate (+ frais de timbres).

  Toutes amendes ou doubles droits resteront à la charge du PRENEUR, sauf cas de négligence de l'AGENCE.
]

#art("Honoraires de renouvellement de bail")[
  À chaque renouvellement, le PRENEUR s'engage à verser à l'AGENCE des honoraires de renouvellement de bail
  correspondant à #fees.renewalFeeRate du loyer annuel.
]

#block(breakable: false)[
#art("Domicile et attribution de juridiction")[
  Pour l'exécution des présentes et de leurs suites, les PARTIES font élection de domicile en leur domicile ou siège
  social indiqué en tête des présentes. Tout litige ou contestation qui pourrait surgir à l'occasion des présentes
  devra au préalable faire l'objet d'un règlement à l'amiable. À défaut de règlement à l'amiable, les PARTIES
  pourront saisir le tribunal compétent.
]

#execution(b, d.execution)
]
