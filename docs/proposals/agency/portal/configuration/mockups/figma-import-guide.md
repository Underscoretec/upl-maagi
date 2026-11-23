# Figma/Sketch Import Guide

This guide explains how to use the design specifications to create high-fidelity mockups in Figma or Sketch.

---

## Quick Start

### Option 1: Start from Scratch (Recommended)

1. **Create new Figma file**
2. **Import design tokens** using Tokens Studio plugin
3. **Build component library** following specs
4. **Create mockup screens** using components

### Option 2: Use Figma Community Template

Search Figma Community for:
- "Admin Dashboard Template"
- "SaaS Configuration UI"
- "Settings Panel Template"

Then customize with MAAGI design tokens.

### Option 3: Use Tailwind UI Kit

Import Tailwind UI components for Figma:
- https://www.figma.com/community/file/958663480936950418

Then apply MAAGI brand colors and tokens.

---

## Step-by-Step Figma Setup

### Step 1: File Structure

Create pages in this order:

```
📁 MAAGI Agency Configuration
├── 📄 Cover & Info
├── 🎨 Design System
│   ├── Frame: Color Palette
│   ├── Frame: Typography Scale
│   ├── Frame: Spacing System
│   ├── Frame: Component States
│   └── Frame: Icon Library
├── 🧩 Components
│   ├── Frame: Buttons
│   ├── Frame: Inputs & Forms
│   ├── Frame: Cards
│   ├── Frame: Navigation
│   ├── Frame: Modals
│   └── Frame: Tables
├── 📱 Alternative 1: Unified Hub
│   ├── Frame: Full Page (1440×900)
│   ├── Frame: Team Management
│   ├── Frame: Custom Roles
│   ├── Frame: Notifications
│   └── ...
├── 📱 Alternative 2: Modular Dashboard
│   ├── Frame: Dashboard Overview (1440×900)
│   ├── Frame: Module Detail Views
│   └── ...
└── 📱 Alternative 3: Wizard
    ├── Frame: Step 1
    ├── Frame: Step 2
    └── ...
```

### Step 2: Install Plugins

**Required Plugins:**
1. **Tokens Studio for Figma** - Import design tokens
2. **Iconify** - Access Heroicons
3. **Content Reel** - Generate placeholder content
4. **Contrast** - Check color accessibility

**Optional Plugins:**
5. **Auto Layout** - Improve component structure
6. **Figma to Code** - Export HTML/CSS

### Step 3: Set Up Design Tokens

#### Install Tokens Studio

1. Plugins → Browse plugins → "Tokens Studio for Figma"
2. Install and open plugin
3. Click "Import" → "JSON file"
4. Paste the design tokens from `design-system.md`
5. Click "Apply to document"

#### Create Color Styles

In Figma:
1. Select any shape
2. Open Color Picker
3. Click "+" to create new style
4. Name using pattern: `Primary/500`, `Gray/50`, etc.
5. Repeat for all token colors

**Quick method**: Use plugin "Styles Generator"

### Step 4: Set Up Typography

#### Import Inter Font

1. Google Fonts → Download "Inter" family
2. Install on your system
3. In Figma: Text → Font → Select "Inter"

#### Create Text Styles

Create these text styles (Select text → "Type settings" → Create style):

```
Display/Large      → 36px, Bold, #111827
Display/Regular    → 30px, Bold, #111827
Heading/H1         → 24px, Bold, #111827
Heading/H2         → 20px, Semibold, #374151
Heading/H3         → 18px, Semibold, #4B5563
Body/Large         → 16px, Regular, #374151
Body/Regular       → 14px, Regular, #4B5563
Body/Small         → 12px, Regular, #6B7280
Label/Medium       → 14px, Medium, #374151
Button/Default     → 14px, Semibold, White
Caption/Regular    → 12px, Regular, #9CA3AF
```

### Step 5: Create Base Components

#### Button Component

1. **Create frame**: 40px height, auto-width
2. **Add auto-layout**:
   - Horizontal direction
   - Padding: 12px (left/right), 10px (top/bottom)
   - Gap: 8px (for icon + text)
3. **Add text**: "Button", apply Button text style
4. **Set background**: Primary-600 (#2563EB)
5. **Set corner radius**: 6px
6. **Create component**: Cmd/Ctrl + Alt + K
7. **Add variants**:
   - Size: Small, Medium, Large
   - Variant: Primary, Secondary, Destructive
   - State: Default, Hover, Active, Disabled
8. **Configure each variant** per design specs

#### Input Component

1. **Create frame**: 40px height, 320px width
2. **Add auto-layout**:
   - Horizontal direction
   - Padding: 10px 12px
3. **Add text**: "Placeholder text"
4. **Set border**: 1px, Gray-300
5. **Set corner radius**: 6px
6. **Create component**
7. **Add variants**:
   - State: Default, Hover, Focus, Error, Disabled
   - With Icon: True/False
8. **Add interactive elements** (hover effects)

#### Card Component

1. **Create frame**: Min 240px height, 360px width
2. **Set background**: White
3. **Set border**: 1px, Gray-200
4. **Set corner radius**: 12px
5. **Add shadow**: Medium (0 4px 6px rgba(0,0,0,0.1))
6. **Add auto-layout**: Vertical, 24px padding
7. **Add content sections**:
   - Header (icon + title + badge)
   - Body (description + metadata)
   - Footer (actions)
8. **Create component** with variants

### Step 6: Build Screen Layouts

#### Alternative 1: Unified Hub

**Frame setup:**
- Size: 1440×900 (desktop) or 375×812 (mobile)
- Background: Gray-50 (#F9FAFB)

**Layout structure:**
```
[Sidebar - 256px]  [Content Area - Remaining width]
├─ Logo            ├─ Header (h1 + breadcrumbs)
├─ Navigation      ├─ Content Cards
│  ├─ Profile      │  ├─ Agency Info
│  ├─ Team         │  ├─ Team Management
│  ├─ Roles        │  └─ ...
│  └─ ...          └─ Footer
└─ Footer
```

1. Create sidebar frame (256px fixed width)
2. Create content frame (fill remaining)
3. Use components for navigation items
4. Add content using card components
5. Apply proper spacing (24px between sections)

#### Alternative 2: Dashboard

**Dashboard layout:**
```
[Full Width]
├─ Page Header
├─ Stats Row (4 cards, equal width)
├─ Section: Core Settings
│  └─ 2-column grid of module cards
├─ Section: Communication
│  └─ 2-column grid of module cards
└─ ...
```

1. Create stats row (auto-layout, horizontal, gap 24px)
2. Place 4 stat cards (use component variants)
3. Create section headers (24px Semibold)
4. Create grid layouts for module cards
5. Apply 32px spacing between sections

#### Alternative 3: Wizard

**Wizard layout:**
```
[Centered Container - 896px max]
├─ Header (title + description)
├─ Progress Bar
├─ Step Content Card
│  └─ Form fields / content
└─ Navigation (Previous + Next buttons)
```

1. Create container (896px max, centered)
2. Add progress bar component
3. Create content card (white, rounded, shadow)
4. Add form components inside
5. Add navigation buttons at bottom

### Step 7: Create Interactive Prototype

1. **Select frame** to start from (e.g., Dashboard)
2. **Switch to Prototype mode** (right panel)
3. **Add interactions**:
   - Click button → Navigate to detail view
   - Hover card → Show hover state
   - Click tab → Switch content
4. **Set transitions**:
   - Smart animate (300ms ease-out)
   - Instant for simple changes
5. **Preview** (click Play button top-right)

### Step 8: Prepare for Handoff

1. **Organize layers** with clear naming:
   - `Button/Primary/Medium/Default`
   - `Card/Module/Team Management`
2. **Add annotations** using text layers
3. **Document interactions** in prototype
4. **Enable Inspect mode** in share settings
5. **Share with developers**:
   - Share link with "Can view" permission
   - Enable "Copy code" in sharing settings

---

## Screen-by-Screen Mockup Guide

### Alternative 1: Unified Settings Hub

#### Main Settings Page

**Components needed:**
- Sidebar navigation (256px)
- Settings content panels
- Form inputs (text, select, textarea)
- Save button
- Success toast

**Layout:**
```
Frame: 1440×900px
├─ Sidebar (256px)
│  ├─ Logo (32px height)
│  ├─ Nav items (40px height each)
│  │  Active: Primary-50 bg, Primary-600 text, 4px left border
│  │  Inactive: Gray-100 bg on hover
│  └─ 16px padding
│
└─ Content (1184px)
   ├─ Header
   │  ├─ Title (24px Bold)
   │  ├─ Description (14px Regular, Gray-500)
   │  └─ 32px bottom margin
   │
   ├─ Form Section
   │  ├─ White card (24px padding, 8px radius)
   │  ├─ Section title (18px Semibold)
   │  ├─ Form grid (2 columns, 24px gap)
   │  └─ Save button (bottom-right)
   │
   └─ 24px padding all around
```

#### Team Invitation Form

**Special components:**
- Email input with validation
- Role dropdown (searchable)
- Bulk upload zone (drag & drop)
- Pending invitations table

**Layout details:**
```
Single Invitation Card
├─ 24px padding
├─ Form fields (stack vertical, 20px gap)
│  ├─ Email (full width)
│  ├─ Role (half width) + Department (half width)
│  └─ Message (full width, 3 rows textarea)
└─ Action button (right-aligned)

Bulk Upload Card
├─ Dashed border (Gray-300)
├─ 48px padding
├─ Center-aligned content
│  ├─ Upload icon (48px, Gray-400)
│  ├─ Text "Drag and drop..."
│  └─ Browse button
└─ Format hint below

Invitations Table
├─ Full width
├─ Columns: Email, Role, Status, Sent, Actions
├─ Row height: 56px
├─ Status badges (color-coded)
└─ Action buttons (Resend, Revoke)
```

#### Permission Builder

**Special components:**
- Permission tree (nested checkboxes)
- Search input (filters permissions)
- Category accordion
- Permission counter

**Layout:**
```
Permission Builder
├─ Header section
│  ├─ Role name input
│  ├─ Description textarea
│  └─ Category radio buttons
│
├─ Permission section
│  ├─ Search bar (sticky)
│  ├─ Category filters (chips)
│  └─ Permission tree
│     ├─ Category header (collapsible)
│     │  ├─ Checkbox (select all in category)
│     │  ├─ Icon (16px)
│     │  └─ Count badge
│     │
│     └─ Permission list
│        ├─ Indent: 24px per level
│        ├─ Checkbox + Label
│        └─ Sub-permissions (indented)
│
└─ Footer
   ├─ Permission summary (12 of 87 selected)
   └─ Action buttons (Save as Draft, Create Role)
```

### Alternative 2: Modular Dashboard

#### Dashboard Overview

**Components needed:**
- Stats cards (4-up grid)
- Module cards (2-up grid)
- Section headers
- Quick action buttons

**Layout:**
```
Frame: 1440×900px
├─ Page header (80px height)
│  ├─ Title + description
│  └─ Profile dropdown (right)
│
├─ Stats grid (24px gap)
│  ├─ Stat card × 4 (equal width)
│  │  ├─ Icon (24px)
│  │  ├─ Value (30px Bold)
│  │  ├─ Label (14px Regular)
│  │  └─ Trend indicator
│  └─ 32px bottom margin
│
├─ Sections (32px gap between)
│  ├─ Section header (20px Semibold)
│  └─ Module grid (2 columns, 24px gap)
│     └─ Module card (min 240px height)
│
└─ 24px padding
```

#### Module Card Detail

**Layout:**
```
Module Card (360px × 240px min)
├─ Header (48px icon + title)
│  ├─ Icon container (48×48px, 12px radius)
│  │  ├─ Background: varies by status
│  │  └─ Icon: 24px white
│  │
│  ├─ Title (18px Semibold) - 12px left
│  └─ Status badge (below title)
│
├─ Description (14px Regular, Gray-600)
├─ Secondary text (12px Regular, Gray-500)
│
├─ Badges (if present)
│  └─ Flex wrap, 8px gap
│
└─ Footer (space-between)
   ├─ Primary action button
   └─ View link (14px Medium, Primary-600)
```

### Alternative 3: Wizard Setup

#### Wizard Shell

**Components needed:**
- Progress bar (custom)
- Step indicator
- Wizard card
- Navigation buttons

**Layout:**
```
Frame: 1440×900px (full screen)
├─ Background: Gray-50
│
├─ Container (896px max, centered)
│  ├─ Header (text-center)
│  │  ├─ Title (36px Bold)
│  │  └─ Description (18px Regular)
│  │
│  ├─ Progress bar
│  │  ├─ Width: 100%
│  │  ├─ Height: 8px
│  │  ├─ Background: Gray-200
│  │  ├─ Fill: Primary-600 (animated width)
│  │  └─ 32px bottom margin
│  │
│  ├─ Steps indicator
│  │  ├─ Step chips (inline)
│  │  │  ├─ Completed: Green checkmark
│  │  │  ├─ Current: Primary-600 bg
│  │  │  └─ Pending: Gray-300 bg
│  │  └─ 24px bottom margin
│  │
│  ├─ Content card
│  │  ├─ White background
│  │  ├─ 48px padding
│  │  ├─ 12px border radius
│  │  ├─ Medium shadow
│  │  └─ Min height: 480px
│  │
│  └─ Navigation
│     ├─ Space-between layout
│     ├─ Previous button (left)
│     └─ Next/Finish button (right)
│        └─ Skip link (right, if applicable)
│
└─ 48px padding (top/bottom)
```

#### Wizard Step Content

**Step 1: Agency Info**
```
Content structure:
├─ Section header (20px Semibold)
├─ Form grid (2 columns, 24px gap)
│  ├─ Agency name (full width)
│  ├─ Legal name (full width)
│  ├─ Registration (half) + Tax ID (half)
│  ├─ Email (half) + Phone (half)
│  └─ Address fields (stacked)
│
└─ Helper text with icons
   ├─ Checkmark: Valid field
   └─ Info icon: Field hint
```

**Step 5: Notifications**
```
Content structure:
├─ Section: Notification Channels
│  └─ Toggle cards (stacked)
│     ├─ Email (enabled by default)
│     ├─ SMS (expandable config)
│     └─ WhatsApp (setup required)
│
├─ Section: Automated Notifications
│  ├─ Category: For Renters
│  │  └─ Checkbox list
│  └─ Category: For Owners
│     └─ Checkbox list
│
└─ Tip callout (info icon + text)
```

---

## Component Specifications for Figma

### Button Component Variants

Create a **Button** component with these variants:

**Properties:**
1. Size: Small | Medium | Large
2. Variant: Primary | Secondary | Destructive | Ghost
3. State: Default | Hover | Active | Focus | Disabled
4. Icon: None | Left | Right | Only

**Variant Details:**

| Size | Height | Padding H | Padding V | Font Size |
|------|--------|-----------|-----------|-----------|
| Small | 32px | 16px | 8px | 12px |
| Medium | 40px | 24px | 12px | 14px |
| Large | 48px | 32px | 16px | 16px |

| Variant | Default BG | Hover BG | Text Color |
|---------|-----------|----------|------------|
| Primary | Primary-600 | Primary-700 | White |
| Secondary | White | Gray-50 | Gray-700 |
| Destructive | Red-600 | Red-700 | White |
| Ghost | Transparent | Gray-100 | Gray-700 |

**Auto Layout Settings:**
- Direction: Horizontal
- Gap: 8px (between icon and text)
- Padding: As per size spec
- Resizing: Hug contents
- Alignment: Center, Middle

### Input Component Variants

**Properties:**
1. State: Default | Hover | Focus | Error | Success | Disabled
2. Icon: None | Left | Right | Both
3. Size: Small | Medium | Large

**Variant Details:**

| State | Border Color | Ring | Background |
|-------|-------------|------|------------|
| Default | Gray-300 | None | White |
| Hover | Gray-400 | None | White |
| Focus | Primary-500 | 3px Primary-100 | White |
| Error | Red-500 | 3px Red-100 (focus) | White |
| Success | Green-500 | None | White |
| Disabled | Gray-200 | None | Gray-100 |

**Auto Layout:**
- Direction: Horizontal
- Gap: 12px (for icon spacing)
- Padding: 10px 12px
- Resizing: Fill container (width), Fixed (height 40px)

### Card Component Structure

**Base Card Frame:**
```
Auto Layout: Vertical
├─ Padding: 24px
├─ Gap: 16px
├─ Border: 1px Gray-200
├─ Radius: 8px
├─ Background: White
└─ Shadow: Small

Nested Frames:
├─ Header (auto layout horizontal)
│  ├─ Icon (48×48px frame)
│  ├─ Title + Badge (vertical stack)
│  └─ Actions (right-aligned)
│
├─ Body (auto layout vertical, gap 8px)
│  ├─ Description text
│  ├─ Metadata text
│  └─ Badges (horizontal wrap)
│
└─ Footer (horizontal, space-between)
   ├─ Primary action
   └─ Secondary action
```

### Status Badge Component

**Component Setup:**
```
Frame Properties:
├─ Width: Hug contents
├─ Height: 24px
├─ Padding: 4px 12px
├─ Border radius: 9999px
└─ Auto layout: Horizontal, center align

Variants (by status):
├─ Success: Green-100 bg, Green-700 text
├─ Warning: Orange-100 bg, Orange-700 text
├─ Error: Red-100 bg, Red-700 text
├─ Info: Blue-100 bg, Blue-700 text
└─ Neutral: Gray-100 bg, Gray-700 text

Text:
├─ Font size: 12px
├─ Font weight: Medium (500)
└─ Letter spacing: 0.01em
```

---

## Exporting for Development

### Export Settings

**For Developers:**
1. **Use Figma Inspect**: Share link with "Can view"
2. **Enable Dev Mode**: Allows copying CSS/code
3. **Mark Ready for Dev**: Tag completed screens

**Export Assets:**
1. Icons: SVG format, 24×24px
2. Images: PNG @2x for retina
3. Logos: SVG (vector) + PNG fallback

### Handoff Checklist

- [ ] All screens designed at 1440px width
- [ ] Mobile variants at 375px width
- [ ] All components use auto-layout
- [ ] Text uses defined text styles
- [ ] Colors use defined color styles
- [ ] Spacing uses 4px grid
- [ ] Interactive states defined
- [ ] Prototype flows working
- [ ] Annotations added
- [ ] Assets exported
- [ ] Design specs documented

---

## Tips & Best Practices

### Auto Layout Mastery

1. **Use everywhere possible** - Makes responsive design easier
2. **Set proper resizing**:
   - Fixed: Specific dimensions (buttons)
   - Hug: Wrap content (badges, cards)
   - Fill: Expand to parent (containers)
3. **Nest wisely**: Header (horizontal) inside Card (vertical)

### Component Organization

```
Naming convention:
Component/Variant/Size/State

Examples:
- Button/Primary/Medium/Default
- Input/Text/Medium/Focus
- Card/Module/Default
- Badge/Success/Small
```

### Layer Naming

```
Clear hierarchy:
├─ Dashboard
│  ├─ Header
│  │  ├─ Title
│  │  └─ Profile Menu
│  ├─ Content
│  │  ├─ Stats Row
│  │  │  ├─ Stat Card 1
│  │  │  └─ ...
│  │  └─ Modules Grid
│  └─ Footer
```

### Keyboard Shortcuts

- **Cmd/Ctrl + Alt + K**: Create component
- **Cmd/Ctrl + Alt + B**: Create component set
- **Shift + A**: Add auto-layout
- **Alt + Drag**: Duplicate
- **Cmd/Ctrl + D**: Duplicate (repeat)
- **Alt + Click**: Select nested layer

---

## Getting Help

### Resources

- **Figma Learn**: https://help.figma.com
- **Figma Community**: Search for similar templates
- **YouTube**: "Figma admin dashboard tutorial"
- **Our Design System**: `design-system.md`

### Questions?

Contact the design team with:
- Screenshot of issue
- Component/screen name
- Specific question

---

**Ready to design? Start with the Design System page!** 🎨
