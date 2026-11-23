# MAAGI Frontend Documentation

## Visual Walkthrough Documentation

This directory contains comprehensive visual documentation for the MAAGI role-based user interface system.

### 📁 Directory Structure

```
frontend/
├── screenshots/                 # Visual interface captures
│   ├── auth/                   # Authentication and login screens
│   ├── renter/                 # Renter portal interface
│   ├── finance/                # Finance manager dashboard
│   ├── property/               # Property manager operations
│   ├── admin/                  # System admin interface
│   ├── agency/                 # Agency admin dashboard
│   ├── common/                 # Cross-role features
│   ├── mobile/                 # Mobile responsive views
│   └── tablet/                 # Tablet interface views
├── videos/                     # Video demonstrations
├── scripts/                    # Automation tools
└── ROLE_BASED_VISUAL_WALKTHROUGH.md  # Main documentation

```

### 🚀 Quick Start

1. **Setup Visual Documentation Structure**
   ```bash
   cd frontend/maagi-ui
   node scripts/setup-visual-walkthrough.cjs
   ```

2. **Ensure Application is Running**
   ```bash
   # Terminal 1: Backend
   make run-local

   # Terminal 2: Frontend
   cd frontend/maagi-ui
   npm run dev
   ```

3. **Capture Screenshots** (Manual)
   - Navigate to `http://localhost:5173/login`
   - Login with test credentials
   - Capture screenshots using browser tools
   - Save to appropriate `/screenshots/{role}/` directory

4. **Capture Screenshots** (Automated)
   ```bash
   cd frontend/maagi-ui
   node scripts/capture-role-walkthroughs.cjs
   ```

### 👥 Test User Credentials

| Role | Email | Password | UI Profile |
|------|-------|----------|------------|
| Renter | `renter@maagi-demo.com` | `password123` | RENTER_PORTAL |
| Finance Manager | `finance@maagi-demo.com` | `password123` | FINANCIAL_DASHBOARD |
| Property Manager | `property@maagi-demo.com` | `password123` | PROPERTY_DASHBOARD |
| System Admin | `admin@maagi-demo.com` | `password123` | ADMIN_DASHBOARD |
| Agency Admin | `agency@maagi-demo.com` | `password123` | AGENCY_DASHBOARD |

### 📊 Current Status

- ✅ **Document Structure**: Complete comprehensive walkthrough document
- ✅ **Directory Setup**: Organized screenshot and video directories
- ✅ **Automation Scripts**: Ready-to-use capture scripts
- ✅ **Placeholder System**: SVG placeholders for all screenshots
- 🔄 **Screenshots**: Ready for capture (replace SVG placeholders)
- 🔄 **Videos**: Placeholder files created, ready for recording

### 🎯 Role-Specific Focus Areas

#### Renter Portal
- **Primary Flow**: Rent payment, maintenance requests, document access
- **Key Features**: Self-service capabilities, communication tools
- **Screenshots**: Dashboard, payment workflow, maintenance request form

#### Finance Manager
- **Primary Flow**: Payment processing, financial reporting, transfer management
- **Key Features**: Batch operations, commission calculations, owner payments
- **Screenshots**: Financial dashboard, batch payment interface, reports

#### Property Manager
- **Primary Flow**: Maintenance coordination, tenant management, inspections
- **Key Features**: Work order management, vendor coordination
- **Screenshots**: Property dashboard, maintenance overview, tenant lifecycle

#### System Admin
- **Primary Flow**: User management, system configuration, monitoring
- **Key Features**: Role assignment, system settings, performance monitoring
- **Screenshots**: Admin dashboard, user management, system configuration

#### Agency Admin
- **Primary Flow**: Multi-property oversight, team management, client relations
- **Key Features**: Portfolio management, performance analytics
- **Screenshots**: Agency dashboard, portfolio overview, team management

### 🔧 Maintenance

#### When to Update
- UI/UX changes or redesigns
- New feature releases
- Role permission modifications
- User feedback indicates confusion

#### Update Process
1. **Backup Current**: Create dated archive of existing screenshots
2. **Capture New**: Use manual or automated capture methods
3. **Replace Files**: Swap SVG placeholders with actual PNG screenshots
4. **Verify Links**: Test all image references in documentation
5. **Commit Changes**: Version control updates with descriptive messages

### 📝 Contributing

#### Adding New Screenshots
1. Follow naming convention: `{feature}-{context}.png`
2. Use consistent viewport size (1920x1080)
3. Ensure stable UI state (no loading indicators)
4. Update corresponding documentation sections

#### Video Guidelines
- Duration: 3-5 minutes per role
- Resolution: 1920x1080, 30fps
- Include brief narration if possible
- Focus on primary user workflows

### 🔗 Related Documentation

- [ROLE_BASED_VISUAL_WALKTHROUGH.md](./ROLE_BASED_VISUAL_WALKTHROUGH.md) - Complete visual documentation
- [SCREENSHOT_INSTRUCTIONS.md](./SCREENSHOT_INSTRUCTIONS.md) - Detailed capture guidelines
- `../../CLAUDE.md` - Project setup and development guidelines

### 📞 Support

For questions about visual documentation:
1. Check the comprehensive walkthrough document
2. Review screenshot instructions
3. Test with provided credentials
4. Verify application is running correctly

---

*Last Updated: 2025-09-27*
*Documentation Status: Structure complete, ready for screenshot capture*