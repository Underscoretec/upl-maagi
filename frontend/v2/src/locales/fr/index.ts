import type { MessageSchema } from '../en'
import agency from './agency.json'
import auth from './auth.json'
import common from './common.json'
import home from './home.json'
import nav from './nav.json'
import theme from './theme.json'
import workspace from './workspace.json'

// Typed against English: a missing or misspelled key fails `npm run type-check`.
const fr: MessageSchema = { agency, auth, common, home, nav, theme, workspace }

export default fr
