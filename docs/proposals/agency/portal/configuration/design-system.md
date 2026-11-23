# Agency Configuration Portal - Design System Specifications

**For**: Figma/Sketch Implementation
**Version**: 1.0
**Last Updated**: 2025-11-22

---

## Table of Contents

1. [Design Tokens](#design-tokens)
2. [Typography](#typography)
3. [Color Palette](#color-palette)
4. [Spacing System](#spacing-system)
5. [Component Library](#component-library)
6. [Layout Grids](#layout-grids)
7. [Responsive Breakpoints](#responsive-breakpoints)
8. [Icon System](#icon-system)
9. [Animation & Transitions](#animation--transitions)

---

## Design Tokens

These tokens can be imported directly into Figma using the Tokens Studio plugin or manually configured.

### Figma Design Tokens (JSON)

```json
{
  "global": {
    "colors": {
      "primary": {
        "50": { "value": "#EFF6FF", "type": "color" },
        "100": { "value": "#DBEAFE", "type": "color" },
        "200": { "value": "#BFDBFE", "type": "color" },
        "300": { "value": "#93C5FD", "type": "color" },
        "400": { "value": "#60A5FA", "type": "color" },
        "500": { "value": "#3B82F6", "type": "color" },
        "600": { "value": "#2563EB", "type": "color" },
        "700": { "value": "#1D4ED8", "type": "color" },
        "800": { "value": "#1E40AF", "type": "color" },
        "900": { "value": "#1E3A8A", "type": "color" }
      },
      "success": {
        "50": { "value": "#F0FDF4", "type": "color" },
        "500": { "value": "#10B981", "type": "color" },
        "700": { "value": "#047857", "type": "color" }
      },
      "warning": {
        "50": { "value": "#FFFBEB", "type": "color" },
        "500": { "value": "#F59E0B", "type": "color" },
        "700": { "value": "#B45309", "type": "color" }
      },
      "error": {
        "50": { "value": "#FEF2F2", "type": "color" },
        "500": { "value": "#EF4444", "type": "color" },
        "700": { "value": "#B91C1C", "type": "color" }
      },
      "gray": {
        "50": { "value": "#F9FAFB", "type": "color" },
        "100": { "value": "#F3F4F6", "type": "color" },
        "200": { "value": "#E5E7EB", "type": "color" },
        "300": { "value": "#D1D5DB", "type": "color" },
        "400": { "value": "#9CA3AF", "type": "color" },
        "500": { "value": "#6B7280", "type": "color" },
        "600": { "value": "#4B5563", "type": "color" },
        "700": { "value": "#374151", "type": "color" },
        "800": { "value": "#1F2937", "type": "color" },
        "900": { "value": "#111827", "type": "color" }
      }
    },
    "spacing": {
      "0": { "value": "0", "type": "spacing" },
      "1": { "value": "4px", "type": "spacing" },
      "2": { "value": "8px", "type": "spacing" },
      "3": { "value": "12px", "type": "spacing" },
      "4": { "value": "16px", "type": "spacing" },
      "5": { "value": "20px", "type": "spacing" },
      "6": { "value": "24px", "type": "spacing" },
      "8": { "value": "32px", "type": "spacing" },
      "10": { "value": "40px", "type": "spacing" },
      "12": { "value": "48px", "type": "spacing" },
      "16": { "value": "64px", "type": "spacing" },
      "20": { "value": "80px", "type": "spacing" }
    },
    "borderRadius": {
      "none": { "value": "0", "type": "borderRadius" },
      "sm": { "value": "4px", "type": "borderRadius" },
      "base": { "value": "6px", "type": "borderRadius" },
      "md": { "value": "8px", "type": "borderRadius" },
      "lg": { "value": "12px", "type": "borderRadius" },
      "xl": { "value": "16px", "type": "borderRadius" },
      "2xl": { "value": "24px", "type": "borderRadius" },
      "full": { "value": "9999px", "type": "borderRadius" }
    },
    "fontSizes": {
      "xs": { "value": "12px", "type": "fontSizes" },
      "sm": { "value": "14px", "type": "fontSizes" },
      "base": { "value": "16px", "type": "fontSizes" },
      "lg": { "value": "18px", "type": "fontSizes" },
      "xl": { "value": "20px", "type": "fontSizes" },
      "2xl": { "value": "24px", "type": "fontSizes" },
      "3xl": { "value": "30px", "type": "fontSizes" },
      "4xl": { "value": "36px", "type": "fontSizes" }
    },
    "fontWeights": {
      "normal": { "value": "400", "type": "fontWeights" },
      "medium": { "value": "500", "type": "fontWeights" },
      "semibold": { "value": "600", "type": "fontWeights" },
      "bold": { "value": "700", "type": "fontWeights" }
    },
    "lineHeights": {
      "tight": { "value": "1.25", "type": "lineHeights" },
      "normal": { "value": "1.5", "type": "lineHeights" },
      "relaxed": { "value": "1.75", "type": "lineHeights" }
    }
  }
}
```

---

## Typography

### Font Families

**Primary Font**: Inter
- Available via Google Fonts: `https://fonts.google.com/specimen/Inter`
- Weights used: 400 (Regular), 500 (Medium), 600 (Semibold), 700 (Bold)

**Fallback**: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif

### Type Scale

| Element | Size | Weight | Line Height | Letter Spacing |
|---------|------|--------|-------------|----------------|
| **Display Large** | 36px (2.25rem) | Bold (700) | 1.1 (40px) | -0.02em |
| **Display** | 30px (1.875rem) | Bold (700) | 1.2 (36px) | -0.01em |
| **Heading 1** | 24px (1.5rem) | Bold (700) | 1.3 (32px) | -0.01em |
| **Heading 2** | 20px (1.25rem) | Semibold (600) | 1.4 (28px) | 0 |
| **Heading 3** | 18px (1.125rem) | Semibold (600) | 1.5 (27px) | 0 |
| **Body Large** | 16px (1rem) | Regular (400) | 1.5 (24px) | 0 |
| **Body** | 14px (0.875rem) | Regular (400) | 1.5 (21px) | 0 |
| **Body Small** | 12px (0.75rem) | Regular (400) | 1.5 (18px) | 0.01em |
| **Label** | 14px (0.875rem) | Medium (500) | 1.4 (20px) | 0 |
| **Button** | 14px (0.875rem) | Semibold (600) | 1.4 (20px) | 0.01em |
| **Caption** | 12px (0.75rem) | Regular (400) | 1.3 (16px) | 0.02em |

### Figma Text Styles Setup

```
Text Styles/
├── Display/
│   ├── Large (36px, Bold, #111827)
│   └── Regular (30px, Bold, #111827)
├── Heading/
│   ├── H1 (24px, Bold, #111827)
│   ├── H2 (20px, Semibold, #374151)
│   └── H3 (18px, Semibold, #4B5563)
├── Body/
│   ├── Large (16px, Regular, #374151)
│   ├── Regular (14px, Regular, #4B5563)
│   └── Small (12px, Regular, #6B7280)
├── Label/
│   └── Medium (14px, Medium, #374151)
├── Button/
│   └── Default (14px, Semibold, varies)
└── Caption/
    └── Regular (12px, Regular, #9CA3AF)
```

---

## Color Palette

### Brand Colors

```
Primary Blue (#3B82F6)
├── Used for: Primary actions, links, focus states
├── States:
│   ├── Default: #3B82F6
│   ├── Hover: #2563EB
│   ├── Active: #1D4ED8
│   └── Disabled: #BFDBFE (opacity 50%)
└── Backgrounds:
    ├── Light: #EFF6FF
    └── Medium: #DBEAFE

Secondary Green (#10B981)
├── Used for: Success states, confirmations
├── States:
│   ├── Default: #10B981
│   ├── Hover: #059669
│   └── Active: #047857
└── Backgrounds:
    ├── Light: #F0FDF4
    └── Medium: #D1FAE5

Warning Orange (#F59E0B)
├── Used for: Warnings, incomplete states
├── States:
│   ├── Default: #F59E0B
│   ├── Hover: #D97706
│   └── Active: #B45309
└── Backgrounds:
    ├── Light: #FFFBEB
    └── Medium: #FEF3C7

Error Red (#EF4444)
├── Used for: Errors, destructive actions
├── States:
│   ├── Default: #EF4444
│   ├── Hover: #DC2626
│   └── Active: #B91C1C
└── Backgrounds:
    ├── Light: #FEF2F2
    └── Medium: #FEE2E2
```

### Neutral Colors (Grays)

```
Text Colors:
├── Primary: #111827 (Gray-900) - Headlines, important text
├── Secondary: #374151 (Gray-700) - Body text, labels
├── Tertiary: #6B7280 (Gray-500) - Helper text
└── Disabled: #9CA3AF (Gray-400) - Disabled elements

Background Colors:
├── Page: #F9FAFB (Gray-50) - App background
├── Surface: #FFFFFF (White) - Card backgrounds
├── Hover: #F3F4F6 (Gray-100) - Hover states
└── Border: #E5E7EB (Gray-200) - Dividers, borders
```

### Semantic Color Usage

| Purpose | Color | Background | Border | Text |
|---------|-------|------------|--------|------|
| **Success** | Green-500 | Green-50 | Green-200 | Green-700 |
| **Warning** | Orange-500 | Orange-50 | Orange-200 | Orange-700 |
| **Error** | Red-500 | Red-50 | Red-200 | Red-700 |
| **Info** | Blue-500 | Blue-50 | Blue-200 | Blue-700 |

---

## Spacing System

Based on **4px base unit** (Tailwind-compatible)

### Spacing Scale

```
0   = 0px
1   = 4px    (0.25rem)
2   = 8px    (0.5rem)
3   = 12px   (0.75rem)
4   = 16px   (1rem)     ← Most common spacing
5   = 20px   (1.25rem)
6   = 24px   (1.5rem)   ← Card padding
8   = 32px   (2rem)
10  = 40px   (2.5rem)
12  = 48px   (3rem)
16  = 64px   (4rem)
20  = 80px   (5rem)
```

### Common Spacing Patterns

**Component Internal Padding:**
- Small: 12px (spacing-3)
- Medium: 16px (spacing-4)
- Large: 24px (spacing-6)

**Gaps Between Elements:**
- Tight: 8px (spacing-2)
- Normal: 16px (spacing-4)
- Relaxed: 24px (spacing-6)
- Loose: 32px (spacing-8)

**Section Spacing:**
- Between sections: 32px (spacing-8)
- Page margins: 24px (spacing-6)

---

## Component Library

### 1. Buttons

#### Primary Button

**Specifications:**
```
Size: Medium (default)
├── Height: 40px
├── Padding: 12px 24px
├── Border Radius: 6px
├── Font: 14px Semibold
└── Min Width: 80px

States:
├── Default:
│   ├── Background: Primary-600 (#2563EB)
│   ├── Text: White
│   └── Border: None
├── Hover:
│   ├── Background: Primary-700 (#1D4ED8)
│   └── Shadow: 0 1px 2px rgba(0,0,0,0.05)
├── Active:
│   ├── Background: Primary-800 (#1E40AF)
│   └── Shadow: Inset 0 2px 4px rgba(0,0,0,0.06)
├── Focus:
│   ├── Background: Primary-600
│   └── Ring: 3px Primary-200 (offset 2px)
└── Disabled:
    ├── Background: Gray-300 (#D1D5DB)
    ├── Text: Gray-500 (#6B7280)
    └── Cursor: not-allowed
```

**Variants:**
- Small: Height 32px, Padding 8px 16px, Font 12px
- Large: Height 48px, Padding 16px 32px, Font 16px

#### Secondary Button

```
States:
├── Default:
│   ├── Background: White
│   ├── Text: Gray-700
│   ├── Border: 1px Gray-300
│   └── Shadow: 0 1px 2px rgba(0,0,0,0.05)
├── Hover:
│   ├── Background: Gray-50
│   └── Border: Gray-400
└── ... (similar state patterns)
```

#### Destructive Button

```
States:
├── Default:
│   ├── Background: Red-600 (#DC2626)
│   ├── Text: White
│   └── Border: None
└── ... (similar to primary with red colors)
```

### 2. Form Inputs

#### Text Input

**Specifications:**
```
Size: Medium (default)
├── Height: 40px
├── Padding: 10px 12px
├── Border: 1px Gray-300
├── Border Radius: 6px
├── Font: 14px Regular
└── Background: White

States:
├── Default:
│   ├── Border: Gray-300 (#D1D5DB)
│   └── Placeholder: Gray-400
├── Hover:
│   └── Border: Gray-400
├── Focus:
│   ├── Border: Primary-500
│   ├── Ring: 3px Primary-100
│   └── Outline: None
├── Error:
│   ├── Border: Red-500
│   └── Ring: 3px Red-100 (on focus)
├── Success:
│   ├── Border: Green-500
│   └── Icon: Checkmark (right-aligned)
└── Disabled:
    ├── Background: Gray-100
    ├── Border: Gray-200
    └── Cursor: not-allowed
```

**With Icon:**
- Icon position: Left or Right
- Icon size: 20px
- Icon color: Gray-400
- Padding adjustment: Add 36px on icon side

**With Label:**
- Label font: 14px Medium
- Label color: Gray-700
- Label margin: 8px below label

**With Helper Text:**
- Font: 12px Regular
- Color: Gray-500 (normal), Red-600 (error)
- Margin: 6px above input

### 3. Cards

#### Base Card

**Specifications:**
```
Layout:
├── Background: White
├── Border: 1px Gray-200
├── Border Radius: 8px
├── Padding: 24px
└── Shadow: 0 1px 3px rgba(0,0,0,0.1)

States:
├── Default: (as above)
├── Hover (interactive):
│   └── Shadow: 0 4px 6px rgba(0,0,0,0.1)
└── Active:
    └── Border: Primary-500
```

#### Module Card (Alternative 2)

**Specifications:**
```
Size: Standard
├── Min Height: 240px
├── Padding: 24px
└── Border Radius: 12px

Header:
├── Icon Container:
│   ├── Size: 48px × 48px
│   ├── Border Radius: 12px
│   ├── Background: (varies by status)
│   └── Icon: 24px white
├── Title:
│   ├── Font: 18px Semibold
│   ├── Color: Gray-900
│   └── Margin: 12px top
└── Status Badge:
    └── Position: Below title, 8px margin

Body:
├── Description: 14px Regular, Gray-600
├── Secondary Text: 12px Regular, Gray-500
└── Badges: Flex row, 8px gap, 12px top margin

Footer:
├── Margin: 24px top
├── Layout: Space between
└── Buttons:
    ├── Primary Action: Primary button (if present)
    └── View Link: 14px Medium, Primary-600
```

### 4. Status Badges

**Specifications:**
```
Size: Small (default)
├── Height: 24px
├── Padding: 4px 12px
├── Border Radius: 9999px (full)
├── Font: 12px Medium
└── Display: Inline-flex, center-aligned

Variants:
├── Success:
│   ├── Background: Green-100
│   ├── Text: Green-700
│   └── Border: 1px Green-200
├── Warning:
│   ├── Background: Orange-100
│   ├── Text: Orange-700
│   └── Border: 1px Orange-200
├── Error:
│   ├── Background: Red-100
│   ├── Text: Red-700
│   └── Border: 1px Red-200
├── Info:
│   ├── Background: Blue-100
│   ├── Text: Blue-700
│   └── Border: 1px Blue-200
└── Neutral:
    ├── Background: Gray-100
    ├── Text: Gray-700
    └── Border: 1px Gray-200
```

### 5. Modal Dialogs

**Specifications:**
```
Overlay:
├── Background: rgba(0, 0, 0, 0.5)
├── Backdrop Filter: blur(4px)
└── Z-Index: 1000

Modal Container:
├── Max Width: 640px (md)
├── Background: White
├── Border Radius: 12px
├── Shadow: 0 20px 25px rgba(0,0,0,0.1)
└── Padding: 0 (content has padding)

Header:
├── Padding: 24px 24px 16px
├── Border Bottom: 1px Gray-200
└── Content:
    ├── Title: 20px Semibold, Gray-900
    ├── Close Button: 32px × 32px, top-right
    └── Icon (optional): 24px, left of title

Body:
├── Padding: 24px
├── Max Height: calc(100vh - 200px)
└── Overflow: Auto

Footer:
├── Padding: 16px 24px 24px
├── Border Top: 1px Gray-200
├── Layout: Flex, justify-end, gap 12px
└── Buttons: Secondary (Cancel) + Primary (Action)
```

### 6. Tables

**Specifications:**
```
Container:
├── Border: 1px Gray-200
├── Border Radius: 8px
└── Overflow: Hidden

Header:
├── Background: Gray-50
├── Border Bottom: 1px Gray-200
└── Cell:
    ├── Padding: 12px 24px
    ├── Font: 12px Semibold, Uppercase
    ├── Color: Gray-500
    └── Letter Spacing: 0.05em

Body Row:
├── Background: White
├── Border Bottom: 1px Gray-200
├── Hover: Background Gray-50
└── Cell:
    ├── Padding: 16px 24px
    ├── Font: 14px Regular
    └── Color: Gray-900 (primary), Gray-600 (secondary)

Striped (Optional):
└── Odd Rows: Background Gray-50

Compact Variant:
└── Cell Padding: 8px 16px
```

### 7. Navigation Tabs

**Specifications:**
```
Container:
├── Border Bottom: 2px Gray-200
└── Padding Bottom: 0

Tab:
├── Padding: 12px 16px
├── Font: 14px Medium
├── Position: Relative
└── Border Bottom: 2px (indicator)

States:
├── Default:
│   ├── Text: Gray-500
│   ├── Border: Transparent
│   └── Hover: Text Gray-700, Background Gray-50
├── Active:
│   ├── Text: Primary-600
│   ├── Border: Primary-600
│   └── Font Weight: Semibold
└── Disabled:
    ├── Text: Gray-300
    └── Cursor: not-allowed

With Count Badge:
└── Badge: 8px left margin, Gray background
```

### 8. Progress Bar

**Specifications:**
```
Container:
├── Height: 8px
├── Background: Gray-200
├── Border Radius: 9999px
└── Overflow: Hidden

Fill:
├── Height: 100%
├── Background: Primary-600 (gradient optional)
├── Border Radius: 9999px
├── Transition: width 0.3s ease
└── Position: Relative

With Label:
├── Text: 14px Medium
├── Color: Gray-700
├── Position: Above bar, 8px margin
└── Percentage: Right-aligned
```

### 9. Dropdown Select

**Specifications:**
```
Trigger:
├── Same as Text Input
├── Icon: ChevronDown, 20px, Gray-400
└── Icon Position: Right, 12px from edge

Dropdown Panel:
├── Background: White
├── Border: 1px Gray-200
├── Border Radius: 8px
├── Shadow: 0 10px 15px rgba(0,0,0,0.1)
├── Max Height: 300px
├── Overflow: Auto
└── Z-Index: 100

Option:
├── Padding: 10px 12px
├── Font: 14px Regular
├── States:
│   ├── Default: Text Gray-700
│   ├── Hover: Background Gray-50
│   ├── Selected: Background Primary-50, Text Primary-700
│   └── Disabled: Text Gray-300

With Search:
└── Search Input: Sticky top, 12px padding, border-bottom
```

### 10. Toast Notifications

**Specifications:**
```
Container:
├── Position: Fixed, bottom-right
├── Spacing: 16px from edges
├── Width: 400px (max)
├── Z-Index: 9999
└── Stack: Multiple toasts, 12px gap

Toast:
├── Background: White
├── Border: 1px (varies by type)
├── Border Radius: 8px
├── Padding: 16px
├── Shadow: 0 10px 15px rgba(0,0,0,0.1)
└── Layout:
    ├── Icon: 24px, left-aligned
    ├── Content: Flex-1, 12px left margin
    └── Close: 24px, right-aligned

Variants:
├── Success:
│   ├── Border: Green-200
│   ├── Icon: Checkmark, Green-500
│   └── Icon Background: Green-50
├── Error:
│   ├── Border: Red-200
│   ├── Icon: X, Red-500
│   └── Icon Background: Red-50
├── Warning:
│   ├── Border: Orange-200
│   ├── Icon: Alert, Orange-500
│   └── Icon Background: Orange-50
└── Info:
    ├── Border: Blue-200
    ├── Icon: Info, Blue-500
    └── Icon Background: Blue-50

Animation:
├── Enter: Slide in from right + fade (300ms)
└── Exit: Slide out to right + fade (300ms)
```

---

## Layout Grids

### Desktop Layout (≥1024px)

```
Container:
├── Max Width: 1280px
├── Padding: 24px
└── Margin: 0 auto

Grid System:
├── Columns: 12
├── Gap: 24px
└── Column Width: Calculated

Sidebar + Content:
├── Sidebar: 3 columns (256px min)
├── Gap: 24px
└── Content: 9 columns (remaining)
```

### Tablet Layout (768px - 1023px)

```
Container:
├── Padding: 20px
└── Margin: 0 auto

Grid System:
├── Columns: 8
├── Gap: 20px
└── Responsive: Stack on smaller viewports
```

### Mobile Layout (<768px)

```
Container:
├── Padding: 16px
└── Full Width

Grid System:
├── Columns: 4
├── Gap: 16px
└── Stack: All cards stack vertically
```

---

## Responsive Breakpoints

```
Mobile:     320px - 767px
Tablet:     768px - 1023px
Desktop:    1024px - 1439px
Wide:       1440px+

Breakpoints (min-width):
├── sm: 640px
├── md: 768px
├── lg: 1024px
├── xl: 1280px
└── 2xl: 1536px
```

---

## Icon System

### Icon Library: Heroicons

**Source**: `@heroicons/vue` (24×24 outline, 20×20 solid)

### Icon Sizes

```
Extra Small: 16px (0.67× scale)
Small:       20px
Medium:      24px (default)
Large:       32px
Extra Large: 48px
```

### Common Icons

| Purpose | Icon Name | Variant |
|---------|-----------|---------|
| Add/Create | `PlusIcon` | Outline |
| Edit | `PencilIcon` | Outline |
| Delete | `TrashIcon` | Outline |
| Settings | `CogIcon` | Outline |
| Search | `MagnifyingGlassIcon` | Outline |
| Filter | `FunnelIcon` | Outline |
| Download | `ArrowDownTrayIcon` | Outline |
| Upload | `ArrowUpTrayIcon` | Outline |
| Close | `XMarkIcon` | Outline |
| Check | `CheckIcon` | Solid |
| Alert | `ExclamationTriangleIcon` | Solid |
| Info | `InformationCircleIcon` | Solid |
| User | `UserIcon` | Outline |
| Team | `UserGroupIcon` | Outline |
| Building | `BuildingOfficeIcon` | Outline |
| Document | `DocumentIcon` | Outline |
| Bell | `BellIcon` | Outline |
| Email | `EnvelopeIcon` | Outline |
| Phone | `PhoneIcon` | Outline |

---

## Animation & Transitions

### Duration Scale

```
Fast:    150ms  - Hover states, simple fades
Normal:  300ms  - Default transitions, modals
Slow:    500ms  - Complex animations, page transitions
```

### Easing Functions

```
ease-in:     cubic-bezier(0.4, 0, 1, 1)       - Deceleration
ease-out:    cubic-bezier(0, 0, 0.2, 1)       - Acceleration (default)
ease-in-out: cubic-bezier(0.4, 0, 0.2, 1)     - Smooth both ends
```

### Common Transitions

```css
/* Hover state */
transition: background-color 150ms ease-out;

/* Focus ring */
transition: box-shadow 200ms ease-out;

/* Modal entrance */
transition: opacity 300ms ease-out,
            transform 300ms ease-out;

/* Dropdown menu */
transition: opacity 200ms ease-out,
            transform 200ms ease-out;
```

---

## Elevation (Shadows)

```
None:   box-shadow: none;

Small:  box-shadow: 0 1px 2px 0 rgba(0, 0, 0, 0.05);
        └─ Cards at rest

Medium: box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1),
                    0 2px 4px -1px rgba(0, 0, 0, 0.06);
        └─ Cards on hover, dropdowns

Large:  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1),
                    0 4px 6px -2px rgba(0, 0, 0, 0.05);
        └─ Modals, popovers

XLarge: box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1),
                    0 10px 10px -5px rgba(0, 0, 0, 0.04);
        └─ Important modals, drawers
```

---

## Focus States (Accessibility)

### Focus Ring Pattern

```css
/* All interactive elements */
.interactive-element:focus {
  outline: none;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.5); /* Primary-500 at 50% */
  border-color: #3B82F6; /* Primary-500 */
}

/* Offset focus ring (for buttons) */
.button:focus {
  outline: none;
  box-shadow: 0 0 0 2px #FFFFFF,
              0 0 0 5px rgba(59, 130, 246, 0.5);
}
```

---

## Figma Setup Instructions

### 1. Create New Figma File

```
File Structure:
├── 📄 Cover (project info)
├── 🎨 Design System
│   ├── Colors
│   ├── Typography
│   ├── Spacing
│   ├── Components
│   └── Icons
├── 📱 Mobile Mockups
├── 💻 Desktop Mockups
└── 📋 Component Library
```

### 2. Import Design Tokens

1. Install "Tokens Studio for Figma" plugin
2. Import the JSON tokens provided above
3. Apply to components

### 3. Create Component Library

**Create components in this order:**
1. Atoms: Buttons, Inputs, Badges
2. Molecules: Cards, Form fields
3. Organisms: Navigation, Modals, Tables

### 4. Use Auto Layout

All components should use **Auto Layout** with:
- Proper padding (spacing tokens)
- Appropriate gaps
- Resizing behavior (hug/fill/fixed)

### 5. Create Variants

Group component states using **Variants**:
- Button: [size, variant, state]
- Input: [size, state, icon]
- Badge: [variant, size]

---

## Next Steps

1. **Import to Figma**: Use design tokens JSON
2. **Create Components**: Start with atoms, build up
3. **Build Mockups**: Use components to create screens
4. **Share for Review**: Invite team for feedback
5. **Developer Handoff**: Use Figma Inspect for specs

---

## Resources

- **Tailwind CSS Docs**: https://tailwindcss.com
- **Heroicons**: https://heroicons.com
- **Figma Tokens**: https://www.figmatokens.com
- **Inter Font**: https://fonts.google.com/specimen/Inter

---

**Questions?** Contact design team for clarification.
