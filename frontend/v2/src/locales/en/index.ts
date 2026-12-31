import account from './account.json'
import advances from './advances.json'
import agency from './agency.json'
import auth from './auth.json'
import calendar from './calendar.json'
import arrears from './arrears.json'
import collections from './collections.json'
import common from './common.json'
import controlCenter from './controlCenter.json'
import dashboard from './dashboard.json'
import engagements from './engagements.json'
import files from './files.json'
import finance from './finance.json'
import home from './home.json'
import imports from './imports.json'
import invoices from './invoices.json'
import leases from './leases.json'
import ledger from './ledger.json'
import maintenance from './maintenance.json'
import moves from './moves.json'
import myWork from './myWork.json'
import nav from './nav.json'
import notifications from './notifications.json'
import owners from './owners.json'
import payments from './payments.json'
import payouts from './payouts.json'
import properties from './properties.json'
import prospects from './prospects.json'
import renters from './renters.json'
import schedules from './schedules.json'
import settings from './settings.json'
import statements from './statements.json'
import team from './team.json'
import theme from './theme.json'
import vendors from './vendors.json'
import workspace from './workspace.json'

const en = {
  account,
  advances,
  agency,
  auth,
  calendar,
  arrears,
  collections,
  common,
  controlCenter,
  dashboard,
  engagements,
  files,
  finance,
  home,
  imports,
  invoices,
  leases,
  ledger,
  maintenance,
  moves,
  nav,
  notifications,
  owners,
  payments,
  myWork,
  payouts,
  properties,
  prospects,
  renters,
  schedules,
  settings,
  statements,
  team,
  theme,
  vendors,
  workspace,
}

/** English is the reference: every other locale must have exactly these keys. */
export type MessageSchema = typeof en

export default en
