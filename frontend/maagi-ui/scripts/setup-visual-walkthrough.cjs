/**
 * Setup script for MAAGI Visual Walkthrough Documentation
 *
 * This script creates the directory structure and placeholder files
 * for the role-based visual walkthrough documentation.
 */

/* eslint-disable @typescript-eslint/no-require-imports */
const fs = require('fs');
const path = require('path');

const DOCS_DIR = '../../docs/implementation/frontend';
const SCREENSHOT_DIR = `${DOCS_DIR}/screenshots`;
const VIDEO_DIR = `${DOCS_DIR}/videos`;

// Directory structure for screenshots
const SCREENSHOT_CATEGORIES = [
  'auth',
  'renter',
  'finance',
  'property',
  'admin',
  'agency',
  'common',
  'mobile',
  'tablet'
];

// Screenshot files to create placeholders for
const SCREENSHOT_FILES = {
  auth: [
    'login-screen.png',
    'login-filled-renter.png',
    'login-filled-finance.png',
    'role-selection.png'
  ],
  renter: [
    'dashboard-overview.png',
    'payment-workflow.png',
    'maintenance-request.png',
    'documents-section.png'
  ],
  finance: [
    'dashboard-overview.png',
    'payment-processing.png',
    'reports-dashboard.png',
    'transfer-management.png'
  ],
  property: [
    'dashboard-overview.png',
    'maintenance-overview.png',
    'tenant-lifecycle.png',
    'inspection-workflow.png'
  ],
  admin: [
    'dashboard-overview.png',
    'user-management.png',
    'system-configuration.png',
    'monitoring-dashboard.png'
  ],
  agency: [
    'dashboard-overview.png',
    'portfolio-overview.png',
    'team-management.png',
    'crm-overview.png'
  ],
  common: [
    'navigation-system.png',
    'notification-system.png',
    'language-support.png'
  ],
  mobile: [
    'renter-mobile.png',
    'finance-mobile.png',
    'property-mobile.png'
  ],
  tablet: [
    'tablet-overview.png'
  ]
};

class WalkthroughSetup {
  constructor() {
    this.baseDir = path.resolve(DOCS_DIR);
    this.screenshotDir = path.resolve(SCREENSHOT_DIR);
    this.videoDir = path.resolve(VIDEO_DIR);
  }

  ensureDirectories() {
    console.log('📁 Creating directory structure...');

    // Create main directories
    [this.baseDir, this.screenshotDir, this.videoDir].forEach(dir => {
      if (!fs.existsSync(dir)) {
        fs.mkdirSync(dir, { recursive: true });
        console.log(`   Created: ${dir}`);
      }
    });

    // Create screenshot subdirectories
    SCREENSHOT_CATEGORIES.forEach(category => {
      const categoryDir = path.join(this.screenshotDir, category);
      if (!fs.existsSync(categoryDir)) {
        fs.mkdirSync(categoryDir, { recursive: true });
        console.log(`   Created: ${categoryDir}`);
      }
    });

    console.log('✅ Directory structure created');
  }

  createPlaceholderImages() {
    console.log('🖼️  Creating placeholder images...');

    // Create simple SVG placeholders
    Object.entries(SCREENSHOT_FILES).forEach(([category, files]) => {
      files.forEach(filename => {
        const filePath = path.join(this.screenshotDir, category, filename);
        const svgContent = this.generatePlaceholderSVG(category, filename);

        if (!fs.existsSync(filePath)) {
          fs.writeFileSync(filePath.replace('.png', '.svg'), svgContent);
          console.log(`   Created placeholder: ${category}/${filename}`);
        }
      });
    });

    console.log('✅ Placeholder images created');
  }

  generatePlaceholderSVG(category, filename) {
    const title = filename.replace('.png', '').replace(/-/g, ' ').toUpperCase();
    const categoryTitle = category.toUpperCase();

    return `<?xml version="1.0" encoding="UTF-8"?>
<svg width="1920" height="1080" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="grad1" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" style="stop-color:#667eea;stop-opacity:1" />
      <stop offset="100%" style="stop-color:#764ba2;stop-opacity:1" />
    </linearGradient>
  </defs>

  <!-- Background -->
  <rect width="1920" height="1080" fill="url(#grad1)"/>

  <!-- Header -->
  <rect x="0" y="0" width="1920" height="80" fill="rgba(255,255,255,0.1)"/>
  <text x="960" y="50" text-anchor="middle" fill="white" font-family="Arial, sans-serif" font-size="24" font-weight="bold">
    MAAGI Real Estate Management System
  </text>

  <!-- Main content area -->
  <rect x="100" y="120" width="1720" height="900" fill="rgba(255,255,255,0.9)" rx="10"/>

  <!-- Category indicator -->
  <rect x="120" y="140" width="200" height="40" fill="#667eea" rx="5"/>
  <text x="220" y="165" text-anchor="middle" fill="white" font-family="Arial, sans-serif" font-size="16" font-weight="bold">
    ${categoryTitle}
  </text>

  <!-- Main title -->
  <text x="960" y="250" text-anchor="middle" fill="#333" font-family="Arial, sans-serif" font-size="48" font-weight="bold">
    ${title}
  </text>

  <!-- Placeholder content boxes -->
  <rect x="200" y="320" width="400" height="200" fill="#f8f9fa" stroke="#dee2e6" stroke-width="2" rx="5"/>
  <rect x="650" y="320" width="400" height="200" fill="#f8f9fa" stroke="#dee2e6" stroke-width="2" rx="5"/>
  <rect x="1100" y="320" width="400" height="200" fill="#f8f9fa" stroke="#dee2e6" stroke-width="2" rx="5"/>

  <rect x="200" y="560" width="600" height="300" fill="#f8f9fa" stroke="#dee2e6" stroke-width="2" rx="5"/>
  <rect x="850" y="560" width="650" height="300" fill="#f8f9fa" stroke="#dee2e6" stroke-width="2" rx="5"/>

  <!-- Footer -->
  <text x="960" y="1040" text-anchor="middle" fill="rgba(255,255,255,0.7)" font-family="Arial, sans-serif" font-size="14">
    Screenshot Placeholder - To be replaced with actual interface capture
  </text>
</svg>`;
  }

  createInstructionFile() {
    const instructionsPath = path.join(this.baseDir, 'SCREENSHOT_INSTRUCTIONS.md');
    const instructions = `# MAAGI Visual Walkthrough Screenshot Instructions

## Overview
This directory contains the structure for capturing comprehensive screenshots and videos of the MAAGI role-based interface system.

## Directory Structure
\`\`\`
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
\`\`\`

## Screenshot Capture Guidelines

### Prerequisites
1. Ensure both frontend (http://localhost:5173) and backend are running
2. Have test user credentials ready:
   - Renter: \`renter@maagi-demo.com\` / \`password123\`
   - Finance: \`finance@maagi-demo.com\` / \`password123\`
   - Property: \`property@maagi-demo.com\` / \`password123\`
   - Admin: \`admin@maagi-demo.com\` / \`password123\`
   - Agency: \`agency@maagi-demo.com\` / \`password123\`

### Manual Screenshot Process
1. Use browser's full-screen mode (F11)
2. Set viewport to 1920x1080 for consistency
3. Disable browser extensions that might affect UI
4. Use private/incognito mode for clean sessions

### Automated Capture
Run the automated script:
\`\`\`bash
cd frontend/maagi-ui
node scripts/capture-role-walkthroughs.cjs
\`\`\`

### File Naming Convention
- Use descriptive kebab-case names
- Include role prefix where applicable
- Example: \`finance-payment-processing.png\`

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
- \`{role}-walkthrough-{date}.mp4\`
- Example: \`renter-portal-walkthrough-2025-09-27.mp4\`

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
`;

    fs.writeFileSync(instructionsPath, instructions);
    console.log('📋 Created screenshot instructions file');
  }

  createVideoPlaceholders() {
    console.log('🎥 Creating video placeholder files...');

    const videoPlaceholders = [
      'renter-portal-walkthrough.mp4',
      'finance-manager-workflow.mp4',
      'property-manager-operations.mp4',
      'system-admin-tasks.mp4',
      'agency-admin-overview.mp4',
      'role-navigation-demo.mp4',
      'mobile-responsiveness.mp4',
      'multi-language-demo.mp4'
    ];

    videoPlaceholders.forEach(filename => {
      const filePath = path.join(this.videoDir, filename);
      const placeholderContent = `# Video Placeholder: ${filename}

This file serves as a placeholder for the video demonstration of MAAGI role-based interface features.

## Recording Guidelines:
- Resolution: 1920x1080
- Frame Rate: 30fps minimum
- Duration: 3-5 minutes
- Format: MP4 (H.264 codec)
- Audio: Include narration if possible

## Content Structure:
1. Introduction and login
2. Main dashboard overview
3. Key feature demonstrations
4. User workflow examples
5. Summary of capabilities

Replace this placeholder with actual video content.
`;

      if (!fs.existsSync(filePath.replace('.mp4', '.md'))) {
        fs.writeFileSync(filePath.replace('.mp4', '.md'), placeholderContent);
        console.log(`   Created video placeholder: ${filename}`);
      }
    });

    console.log('✅ Video placeholders created');
  }

  setup() {
    console.log('🚀 Setting up MAAGI Visual Walkthrough structure...\n');

    this.ensureDirectories();
    this.createPlaceholderImages();
    this.createVideoPlaceholders();
    this.createInstructionFile();

    console.log('\n🎉 Visual walkthrough setup complete!');
    console.log('\nNext steps:');
    console.log('1. Review the SCREENSHOT_INSTRUCTIONS.md file');
    console.log('2. Capture actual screenshots to replace SVG placeholders');
    console.log('3. Record video demonstrations');
    console.log('4. Update the main walkthrough document with real content');
    console.log('\nDirectories created:');
    console.log(`   📁 Screenshots: ${this.screenshotDir}`);
    console.log(`   📁 Videos: ${this.videoDir}`);
  }
}

// Run setup
const setup = new WalkthroughSetup();
setup.setup();