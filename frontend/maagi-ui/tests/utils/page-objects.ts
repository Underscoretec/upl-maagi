/**
 * Page Object Models
 * 
 * Provides reusable page objects for interacting with different UI profiles
 * and common components in the MAAGI application.
 */

import { Page, Locator, expect } from '@playwright/test'
import { UIProfile } from '@/types/roles'

export class BasePage {
  protected page: Page

  constructor(page: Page) {
    this.page = page
  }

  async goto(url: string) {
    await this.page.goto(url)
  }

  async waitForLoad() {
    await this.page.waitForLoadState('networkidle')
  }

  // Common navigation elements
  get navigation() {
    return this.page.locator('nav, [data-testid="navigation"]')
  }

  get userMenu() {
    return this.page.locator('[data-testid="user-menu"], .user-menu')
  }

  get languageSwitcher() {
    return this.page.locator('[data-testid="language-switcher"], .language-switcher')
  }

  async logout() {
    await this.userMenu.click()
    await this.page.locator('[data-testid="logout"], text="Logout"').click()
    await this.page.waitForURL('**/login')
  }

  async switchLanguage(language: string) {
    await this.languageSwitcher.click()
    await this.page.locator(`[data-lang="${language}"], text="${language}"i`).click()
  }
}

export class LoginPage extends BasePage {
  get emailInput() {
    return this.page.locator('input[name="email"], input[type="email"]')
  }

  get passwordInput() {
    return this.page.locator('input[name="password"], input[type="password"]')
  }

  get loginButton() {
    return this.page.locator('button[type="submit"], .login-button, [data-testid="login-button"]')
  }

  get errorMessage() {
    return this.page.locator('.error-message, [data-testid="error"], .alert-error')
  }

  async login(email: string, password: string) {
    await this.emailInput.fill(email)
    await this.passwordInput.fill(password)
    await this.loginButton.click()
    
    // Wait for navigation away from login page
    await this.page.waitForURL(url => !url.pathname.includes('/login'), { timeout: 15000 })
  }

  async expectLoginError() {
    await expect(this.errorMessage).toBeVisible()
  }
}

export class DashboardPage extends BasePage {
  get header() {
    return this.page.locator('.dashboard-header, h1, [data-testid="dashboard-title"]')
  }

  get welcomeMessage() {
    return this.page.locator('.welcome-message, [data-testid="welcome"]')
  }

  get navigationMenu() {
    return this.page.locator('.navigation-menu, aside nav, [data-testid="nav-menu"]')
  }

  get mainContent() {
    return this.page.locator('main, .main-content, [data-testid="main-content"]')
  }

  async expectDashboardTitle(expectedTitle: string) {
    await expect(this.header).toContainText(expectedTitle)
  }

  async navigateToSection(sectionName: string) {
    const navLink = this.navigationMenu.locator(`text="${sectionName}"i, [data-nav="${sectionName}"]`).first()
    await navLink.click()
    await this.waitForLoad()
  }

  async expectNavigationItem(itemName: string, shouldBeVisible: boolean = true) {
    const navItem = this.navigationMenu.locator(`text="${itemName}"i, [data-nav="${itemName}"]`)
    
    if (shouldBeVisible) {
      await expect(navItem).toBeVisible()
    } else {
      await expect(navItem).not.toBeVisible()
    }
  }
}

export class AdminDashboardPage extends DashboardPage {
  get usersSection() {
    return this.page.locator('[data-testid="users-section"], text="Users"i')
  }

  get rolesSection() {
    return this.page.locator('[data-testid="roles-section"], text="Roles"i')
  }

  get systemSettingsSection() {
    return this.page.locator('[data-testid="system-settings"], text="System Settings"i')
  }

  get organizationsSection() {
    return this.page.locator('[data-testid="organizations"], text="Organizations"i')
  }

  async createNewUser(userData: any) {
    await this.navigateToSection('Users')
    await this.page.locator('button:has-text("Add User"), [data-testid="add-user"]').click()
    
    // Fill user form
    await this.page.fill('[name="firstName"]', userData.firstName)
    await this.page.fill('[name="lastName"]', userData.lastName)
    await this.page.fill('[name="email"]', userData.email)
    
    // Select roles
    if (userData.roles) {
      for (const role of userData.roles) {
        await this.page.check(`[name="roles"][value="${role}"]`)
      }
    }
    
    await this.page.click('button:has-text("Create"), [data-testid="save-user"]')
    await this.waitForLoad()
  }

  async expectAdminFeatures() {
    await expect(this.usersSection).toBeVisible()
    await expect(this.rolesSection).toBeVisible()
    await expect(this.systemSettingsSection).toBeVisible()
  }
}

export class AgencyDashboardPage extends DashboardPage {
  get propertiesSection() {
    return this.page.locator('[data-testid="properties-section"], text="Properties"i')
  }

  get ownersSection() {
    return this.page.locator('[data-testid="owners-section"], text="Owners"i')
  }

  get financialSection() {
    return this.page.locator('[data-testid="financial-section"], text="Financial"i')
  }

  get reportsSection() {
    return this.page.locator('[data-testid="reports-section"], text="Reports"i')
  }

  async addNewProperty(propertyData: any) {
    await this.navigateToSection('Properties')
    await this.page.click('button:has-text("Add Property"), [data-testid="add-property"]')
    
    await this.page.fill('[name="name"]', propertyData.name)
    await this.page.fill('[name="address"]', propertyData.address)
    
    if (propertyData.ownerId) {
      await this.page.selectOption('[name="ownerId"]', propertyData.ownerId)
    }
    
    await this.page.click('button:has-text("Save"), [data-testid="save-property"]')
    await this.waitForLoad()
  }

  async expectAgencyFeatures() {
    await expect(this.propertiesSection).toBeVisible()
    await expect(this.ownersSection).toBeVisible()
    await expect(this.financialSection).toBeVisible()
    await expect(this.reportsSection).toBeVisible()
  }
}

export class PropertyDashboardPage extends DashboardPage {
  get maintenanceSection() {
    return this.page.locator('[data-testid="maintenance-section"], text="Maintenance"i')
  }

  get communicationSection() {
    return this.page.locator('[data-testid="communication-section"], text="Communication"i')
  }

  get rentersSection() {
    return this.page.locator('[data-testid="renters-section"], text="Renters"i')
  }

  async createMaintenanceRequest(requestData: any) {
    await this.navigateToSection('Maintenance')
    await this.page.click('button:has-text("New Request"), [data-testid="new-maintenance"]')
    
    await this.page.fill('[name="title"]', requestData.title)
    await this.page.fill('[name="description"]', requestData.description)
    await this.page.selectOption('[name="priority"]', requestData.priority)
    
    await this.page.click('button:has-text("Create"), [data-testid="save-maintenance"]')
    await this.waitForLoad()
  }

  async expectPropertyManagementFeatures() {
    await expect(this.maintenanceSection).toBeVisible()
    await expect(this.communicationSection).toBeVisible()
    await expect(this.rentersSection).toBeVisible()
  }
}

export class OwnerPortalPage extends DashboardPage {
  get myPropertiesSection() {
    return this.page.locator('[data-testid="my-properties"], text="My Properties"i')
  }

  get financialOverviewSection() {
    return this.page.locator('[data-testid="financial-overview"], text="Financial"i')
  }

  get documentsSection() {
    return this.page.locator('[data-testid="documents-section"], text="Documents"i')
  }

  async viewPropertyDetails(propertyId: string) {
    await this.navigateToSection('My Properties')
    await this.page.click(`[data-property-id="${propertyId}"], .property-card:has-text("${propertyId}")`)
    await this.waitForLoad()
  }

  async expectOwnerFeatures() {
    await expect(this.myPropertiesSection).toBeVisible()
    await expect(this.financialOverviewSection).toBeVisible()
    await expect(this.documentsSection).toBeVisible()
  }
}

export class VendorPortalPage extends DashboardPage {
  get workOrdersSection() {
    return this.page.locator('[data-testid="work-orders"], text="Work Orders"i')
  }

  get invoicesSection() {
    return this.page.locator('[data-testid="invoices-section"], text="Invoices"i')
  }

  async updateWorkOrderStatus(workOrderId: string, status: string) {
    await this.navigateToSection('Work Orders')
    await this.page.click(`[data-work-order-id="${workOrderId}"]`)
    await this.page.selectOption('[name="status"]', status)
    await this.page.click('button:has-text("Update"), [data-testid="update-status"]')
    await this.waitForLoad()
  }

  async expectVendorFeatures() {
    await expect(this.workOrdersSection).toBeVisible()
    await expect(this.invoicesSection).toBeVisible()
  }
}

export class RenterPortalPage extends DashboardPage {
  get maintenanceRequestsSection() {
    return this.page.locator('[data-testid="maintenance-requests"], text="Maintenance"i')
  }

  get messagesSection() {
    return this.page.locator('[data-testid="messages-section"], text="Messages"i')
  }

  get leaseDocumentsSection() {
    return this.page.locator('[data-testid="lease-documents"], text="Documents"i')
  }

  async submitMaintenanceRequest(requestData: any) {
    await this.navigateToSection('Maintenance')
    await this.page.click('button:has-text("Submit Request"), [data-testid="submit-request"]')
    
    await this.page.fill('[name="issue"]', requestData.issue)
    await this.page.fill('[name="description"]', requestData.description)
    
    if (requestData.urgency) {
      await this.page.selectOption('[name="urgency"]', requestData.urgency)
    }
    
    await this.page.click('button:has-text("Submit"), [data-testid="save-request"]')
    await this.waitForLoad()
  }

  async expectRenterFeatures() {
    await expect(this.maintenanceRequestsSection).toBeVisible()
    await expect(this.messagesSection).toBeVisible()
    await expect(this.leaseDocumentsSection).toBeVisible()
  }
}

// Factory function to create appropriate page object based on UI profile
export function createDashboardPage(page: Page, uiProfile: UIProfile): DashboardPage {
  switch (uiProfile) {
    case UIProfile.ADMIN_DASHBOARD:
      return new AdminDashboardPage(page)
    case UIProfile.AGENCY_DASHBOARD:
      return new AgencyDashboardPage(page)
    case UIProfile.PROPERTY_DASHBOARD:
      return new PropertyDashboardPage(page)
    case UIProfile.OWNER_PORTAL:
      return new OwnerPortalPage(page)
    case UIProfile.VENDOR_PORTAL:
      return new VendorPortalPage(page)
    case UIProfile.RENTER_PORTAL:
      return new RenterPortalPage(page)
    default:
      return new DashboardPage(page)
  }
}

// Utility for role-based assertions
export class RoleAssertions {
  constructor(private page: Page) {}

  async expectUIProfileSpecificContent(uiProfile: UIProfile) {
    const dashboardPage = createDashboardPage(this.page, uiProfile)
    
    switch (uiProfile) {
      case UIProfile.ADMIN_DASHBOARD:
        await (dashboardPage as AdminDashboardPage).expectAdminFeatures()
        break
      case UIProfile.AGENCY_DASHBOARD:
        await (dashboardPage as AgencyDashboardPage).expectAgencyFeatures()
        break
      case UIProfile.PROPERTY_DASHBOARD:
        await (dashboardPage as PropertyDashboardPage).expectPropertyManagementFeatures()
        break
      case UIProfile.OWNER_PORTAL:
        await (dashboardPage as OwnerPortalPage).expectOwnerFeatures()
        break
      case UIProfile.VENDOR_PORTAL:
        await (dashboardPage as VendorPortalPage).expectVendorFeatures()
        break
      case UIProfile.RENTER_PORTAL:
        await (dashboardPage as RenterPortalPage).expectRenterFeatures()
        break
    }
  }

  async expectPermissionBasedVisibility(permissions: string[], shouldBeVisible: string[], shouldBeHidden: string[]) {
    for (const item of shouldBeVisible) {
      await expect(this.page.locator(`text="${item}"i, [data-testid*="${item.toLowerCase()}"]`)).toBeVisible()
    }
    
    for (const item of shouldBeHidden) {
      await expect(this.page.locator(`text="${item}"i, [data-testid*="${item.toLowerCase()}"]`)).not.toBeVisible()
    }
  }
}