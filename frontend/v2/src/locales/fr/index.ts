import type { MessageSchema } from '../en'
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

// Typed against English: a missing or misspelled key fails `npm run type-check`.
const fr: MessageSchema = {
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

export default fr
