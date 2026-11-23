# Agency Configuration Portal Mockups

This directory contains mockup descriptions and visual references for the three proposed alternatives for the MAAGI Agency Configuration Portal.

## Mockup Organization

### Alternative 1: Unified Settings Hub
- `alt1-navigation.txt` - Sidebar navigation structure
- `alt1-team-management.txt` - Team invitation and management interface
- `alt1-custom-roles.txt` - Permission builder interface
- `alt1-notifications.txt` - Notification configuration center
- `alt1-templates.txt` - Document template management
- `alt1-payments.txt` - Payment gateway configuration
- `alt1-general.txt` - General agency settings

### Alternative 2: Modular Configuration Dashboard
- `alt2-dashboard.txt` - Main dashboard with module cards
- `alt2-team-module.txt` - Team management module detail
- `alt2-roles-module.txt` - Roles & permissions module
- `alt2-notifications-module.txt` - Notification center module
- `alt2-templates-module.txt` - Document templates module
- `alt2-payments-module.txt` - Payment gateways module
- `alt2-status-indicators.txt` - Configuration health indicators

### Alternative 3: Wizard-Based Setup Experience
- `alt3-wizard-flow.txt` - Complete wizard step progression
- `alt3-step1-agency-info.txt` - Agency information step
- `alt3-step2-branding.txt` - Branding and regional settings step
- `alt3-step3-team.txt` - Team setup step
- `alt3-step4-roles.txt` - Roles and permissions step
- `alt3-step5-notifications.txt` - Notification configuration step
- `alt3-step6-templates.txt` - Document templates step
- `alt3-step7-payments.txt` - Payment gateways step
- `alt3-step8-review.txt` - Review and launch step
- `alt3-post-setup-dashboard.txt` - Post-setup management interface

## ASCII Mockup Format

All mockups are provided in ASCII art format for easy review and modification. They show:
- Layout structure using box-drawing characters
- Interactive elements (buttons, inputs, dropdowns)
- Content hierarchy
- Status indicators
- Action buttons
- Navigation flows

## Visual Design Guidelines

### Colors (Referenced in Mockups)
- Primary: `#1A73E8` (Blue)
- Secondary: `#34A853` (Green)
- Accent: `#FBBC04` (Yellow)
- Success: `#10B981` (Green)
- Warning: `#F59E0B` (Orange)
- Error: `#EF4444` (Red)
- Gray scale: `#111827` to `#F9FAFB`

### Typography
- Headings: Inter, Roboto
- Body: Inter, system fonts
- Monospace: Consolas, Monaco (for codes)

### Status Indicators
- ✅ Complete / Active
- ⚠️ Incomplete / Warning
- ❌ Not configured / Error
- ⏸️ Paused / Skipped
- 🟢 Online / Connected
- 🟡 Testing / Partial
- 🔴 Offline / Disabled

### Icons (Using Emoji Placeholders)
- 🏢 Agency
- 👥 Team
- 🔐 Roles/Permissions
- 🔔 Notifications
- 📄 Documents
- 💳 Payments
- 🌍 Regional
- 🎨 Branding
- 📊 Analytics
- ⚙️ Settings

## Implementation Notes

These mockups are designed to:
1. Align with existing MAAGI design system (Tailwind CSS)
2. Support role-based UI profiles
3. Work with Vue 3 + Composition API
4. Be responsive (mobile, tablet, desktop)
5. Support i18n (English/French)
6. Meet WCAG 2.1 AA accessibility standards

## Converting to Production UI

When implementing these mockups:

1. **Use Existing Components**: Leverage components from `frontend/maagi-ui/src/components/`
2. **Follow Vue Patterns**: Use Composition API, TypeScript, Pinia stores
3. **Tailwind Classes**: Convert box drawings to Tailwind utility classes
4. **Icons**: Replace emoji with Heroicons (`@heroicons/vue`)
5. **Forms**: Use existing form components with validation
6. **Responsive**: Ensure mobile-first responsive design
7. **i18n**: All text must support English/French translations

## Feedback and Iterations

To provide feedback on mockups:
1. Reference the specific mockup file
2. Note the section or element
3. Suggest improvements with rationale
4. Consider user experience implications

## Related Documentation

- Main Proposal: `../agency-configuration-portal-proposal.md`
- Specification: `../../../specifications/000-MAAGI_SPECIFICATIONS-v2.md`
- Documents Module: `../../documents/documents-module-proposal.md`
- API Guidelines: `../../../api/API_GUIDELINES.md`
