# MAAGI Visual Walkthrough Screenshot Instructions

## Overview
This directory contains the structure for capturing comprehensive screenshots and videos of the MAAGI role-based interface system.

## Directory Structure
```
screenshots/
├── auth/           # Login and authentication screens
├── renter/         # Renter portal interface
├── finance/        # Finance manager dashboard
├── property/       # Property manager operations
├── admin/          # System admin interface
├── agency/         # Agency admin dashboard
├── common/         # Cross-role features
├── mobile/         # Mobile responsive views
└── tablet/         # Tablet interface views
```

## Screenshot Capture Guidelines

### Prerequisites
1. Ensure both frontend (http://localhost:5173) and backend are running
2. Have test user credentials ready:
   - Renter: `renter@maagi-demo.com` / `password123`
   - Finance: `finance@maagi-demo.com` / `password123`
   - Property: `property@maagi-demo.com` / `password123`
   - Admin: `admin@maagi-demo.com` / `password123`
   - Agency: `agency@maagi-demo.com` / `password123`

### Manual Screenshot Process
1. Use browser's full-screen mode (F11)
2. Set viewport to 1920x1080 for consistency
3. Disable browser extensions that might affect UI
4. Use private/incognito mode for clean sessions

### Automated Capture
Run the automated script:
```bash
cd frontend/maagi-ui
node scripts/capture-role-walkthroughs.cjs
```

### File Naming Convention
- Use descriptive kebab-case names
- Include role prefix where applicable
- Example: `finance-payment-processing.png`

### Quality Standards
- Full page screenshots showing complete interface
- Consistent browser chrome (hide if possible)
- High resolution (1920x1080 minimum)
- Good lighting/contrast for UI elements
- Stable state (no loading indicators)

## Video Recording Guidelines

### Tools
- Use OBS Studio or similar screen recording software
- Record at 1920x1080, 30fps minimum
- Include audio narration if possible

### Video Structure
1. Introduction (5-10 seconds)
2. Login process (10-15 seconds)
3. Main workflow demonstration (2-4 minutes)
4. Key feature highlights (1-2 minutes)
5. Summary/conclusion (5-10 seconds)

### Video Naming
- `{role}-walkthrough-{date}.mp4`
- Example: `renter-portal-walkthrough-2025-09-27.mp4`

## Post-Processing
1. Optimize images for web (reduce file size without quality loss)
2. Add annotations/callouts where helpful
3. Ensure consistent styling across all screenshots
4. Compress videos appropriately for web delivery

## Update Process
1. Capture new screenshots when UI changes significantly
2. Update documentation to reflect new features
3. Maintain version history of major interface updates
4. Test all screenshot links in documentation

## Notes
- Replace SVG placeholders with actual PNG screenshots
- Maintain aspect ratios and consistent styling
- Consider creating both light and dark theme captures
- Include mobile/responsive breakpoint demonstrations
