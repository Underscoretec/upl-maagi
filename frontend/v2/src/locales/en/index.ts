import account from './account.json'
import agency from './agency.json'
import auth from './auth.json'
import common from './common.json'
import engagements from './engagements.json'
import finance from './finance.json'
import home from './home.json'
import nav from './nav.json'
import owners from './owners.json'
import properties from './properties.json'
import theme from './theme.json'
import workspace from './workspace.json'

const en = {
  account,
  agency,
  auth,
  common,
  engagements,
  finance,
  home,
  nav,
  owners,
  properties,
  theme,
  workspace,
}

/** English is the reference: every other locale must have exactly these keys. */
export type MessageSchema = typeof en

export default en
