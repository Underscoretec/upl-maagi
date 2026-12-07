import agency from './agency.json'
import auth from './auth.json'
import common from './common.json'
import home from './home.json'
import nav from './nav.json'
import theme from './theme.json'
import workspace from './workspace.json'

const en = { agency, auth, common, home, nav, theme, workspace }

/** English is the reference: every other locale must have exactly these keys. */
export type MessageSchema = typeof en

export default en
