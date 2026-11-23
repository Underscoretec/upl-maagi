/**
 * MAAGI Role-Based Visual Walkthrough Capture Script
 *
 * This script automatically captures screenshots and generates video recordings
 * for each user role in the MAAGI system for documentation purposes.
 */

/* eslint-disable @typescript-eslint/no-require-imports */
const { chromium } = require("playwright");
const fs = require("node:fs");
const path = require("node:path");

// Configuration
const BASE_URL = "http://localhost:5173";
const SCREENSHOT_DIR = "../../docs/implementation/frontend/screenshots";
const VIDEO_DIR = "../../docs/implementation/frontend/videos";

// Test user credentials
const USERS = {
	renter: {
		email: "tenant01@maagi-demo.com",
		password: "password123",
		role: "RENTER_PORTAL",
	},
	finance: {
		email: "finance@maagi-demo.com",
		password: "password123",
		role: "FINANCIAL_DASHBOARD",
	},
	property: {
		email: "amadou.diop@example.com@maagi-demo.com",
		password: "password123",
		role: "PROPERTY_DASHBOARD",
	},
	admin: {
		email: "admin@maagi-demo.com",
		password: "password123",
		role: "ADMIN_DASHBOARD",
	},
	agency: {
		email: "manager@maagi-demo.com",
		password: "password123",
		role: "AGENCY_DASHBOARD",
	},
	owner: {
		email: "owner@maagi-demo.com",
		password: "password123",
		role: "OWNER_PORTAL",
	},
	vendor: {
		email: "vendor@maagi-demo.com",
		password: "password123",
		role: "VENDOR_PORTAL",
	},
};

// Screenshot configurations
const SCREENSHOT_CONFIG = {
	fullPage: true,
	animations: "disabled",
	scale: "device",
};

class WalkthroughCapture {
	constructor() {
		this.browser = null;
		this.context = null;
		this.page = null;
	}

	async initialize() {
		console.log("🚀 Initializing browser for walkthrough capture...");

		// Ensure directories exist
		this.ensureDirectories();

		// Launch browser
		this.browser = await chromium.launch({
			headless: false, // Show browser for video recording
			slowMo: 1000, // Slow down for better video capture
		});

		this.context = await this.browser.newContext({
			viewport: { width: 1920, height: 1080 },
			recordVideo: {
				dir: path.resolve(VIDEO_DIR),
				size: { width: 1920, height: 1080 },
			},
		});

		this.page = await this.context.newPage();

		// Disable animations for consistent screenshots
		await this.page.addInitScript(() => {
			const style = document.createElement("style");
			style.innerHTML = `
        *, *::before, *::after {
          animation-duration: 0s !important;
          animation-delay: 0s !important;
          transition-duration: 0s !important;
          transition-delay: 0s !important;
        }
      `;
			document.head.appendChild(style);
		});
	}

	ensureDirectories() {
		const directories = [
			SCREENSHOT_DIR,
			VIDEO_DIR,
			`${SCREENSHOT_DIR}/auth`,
			`${SCREENSHOT_DIR}/renter`,
			`${SCREENSHOT_DIR}/finance`,
			`${SCREENSHOT_DIR}/property`,
			`${SCREENSHOT_DIR}/admin`,
			`${SCREENSHOT_DIR}/agency`,
			`${SCREENSHOT_DIR}/common`,
			`${SCREENSHOT_DIR}/mobile`,
			`${SCREENSHOT_DIR}/tablet`,
		];

		directories.forEach((dir) => {
			const fullPath = path.resolve(dir);
			if (!fs.existsSync(fullPath)) {
				fs.mkdirSync(fullPath, { recursive: true });
				console.log(`📁 Created directory: ${dir}`);
			}
		});
	}

	async login(userType) {
		const user = USERS[userType];
		console.log(`🔐 Logging in as ${userType} (${user.email})...`);

		await this.page.goto(`${BASE_URL}/login`);
		await this.page.waitForLoadState("networkidle");

		// Take login screen screenshot
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/auth/login-screen.png`),
			...SCREENSHOT_CONFIG,
		});

		// Fill login form
		await this.page.fill('input[type="email"]', user.email);
		await this.page.fill('input[type="password"]', user.password);

		// Take filled form screenshot
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/auth/login-filled-${userType}.png`),
			...SCREENSHOT_CONFIG,
		});

		// Submit login
		await this.page.click('button[type="submit"]');
		await this.page.waitForURL("**/dashboard", { timeout: 15000 });
		await this.page.waitForLoadState("networkidle");

		console.log(`✅ Successfully logged in as ${userType}`);
	}

	async captureRenterWalkthrough() {
		console.log("📱 Capturing Renter Portal walkthrough...");

		await this.login("renter");

		// Dashboard overview
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/renter/dashboard-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		// Navigate to payments
		const paymentsLink = this.page
			.locator("nav a")
			.filter({ hasText: /payment|paiement/i })
			.first();
		if ((await paymentsLink.count()) > 0) {
			await paymentsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/renter/payment-workflow.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to maintenance requests
		const maintenanceLink = this.page
			.locator("nav a")
			.filter({ hasText: /maintenance|entretien/i })
			.first();
		if ((await maintenanceLink.count()) > 0) {
			await maintenanceLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/renter/maintenance-request.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to documents
		const documentsLink = this.page
			.locator("nav a")
			.filter({ hasText: /document/i })
			.first();
		if ((await documentsLink.count()) > 0) {
			await documentsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/renter/documents-section.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ Renter Portal walkthrough captured");
	}

	async captureFinanceWalkthrough() {
		console.log("💰 Capturing Finance Manager walkthrough...");

		await this.login("finance");

		// Dashboard overview
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/finance/dashboard-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		// Navigate to payment processing
		const processPaymentsLink = this.page
			.locator("nav a")
			.filter({ hasText: /process.*payment|traitement.*paiement/i })
			.first();
		if ((await processPaymentsLink.count()) > 0) {
			await processPaymentsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/finance/payment-processing.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to reports
		const reportsLink = this.page
			.locator("nav a")
			.filter({ hasText: /report|rapport/i })
			.first();
		if ((await reportsLink.count()) > 0) {
			await reportsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/finance/reports-dashboard.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to transfer management
		const transferLink = this.page
			.locator("nav a")
			.filter({ hasText: /transfer|transfert|virement/i })
			.first();
		if ((await transferLink.count()) > 0) {
			await transferLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/finance/transfer-management.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ Finance Manager walkthrough captured");
	}

	async capturePropertyWalkthrough() {
		console.log("🏢 Capturing Property Manager walkthrough...");

		await this.login("property");

		// Dashboard overview
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/property/dashboard-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		// Navigate to maintenance
		const maintenanceLink = this.page
			.locator("nav a")
			.filter({ hasText: /maintenance|entretien/i })
			.first();
		if ((await maintenanceLink.count()) > 0) {
			await maintenanceLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(
					`${SCREENSHOT_DIR}/property/maintenance-overview.png`,
				),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to tenant management
		const tenantsLink = this.page
			.locator("nav a")
			.filter({ hasText: /tenant|locataire|renter/i })
			.first();
		if ((await tenantsLink.count()) > 0) {
			await tenantsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/property/tenant-lifecycle.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to inspections
		const inspectionsLink = this.page
			.locator("nav a")
			.filter({ hasText: /inspection/i })
			.first();
		if ((await inspectionsLink.count()) > 0) {
			await inspectionsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(
					`${SCREENSHOT_DIR}/property/inspection-workflow.png`,
				),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ Property Manager walkthrough captured");
	}

	async captureAdminWalkthrough() {
		console.log("⚙️ Capturing System Admin walkthrough...");

		await this.login("admin");

		// Dashboard overview
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/admin/dashboard-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		// Navigate to user management
		const usersLink = this.page
			.locator("nav a")
			.filter({ hasText: /user|utilisateur|team|équipe/i })
			.first();
		if ((await usersLink.count()) > 0) {
			await usersLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/admin/user-management.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to system settings
		const settingsLink = this.page
			.locator("nav a")
			.filter({ hasText: /setting|paramètre|config/i })
			.first();
		if ((await settingsLink.count()) > 0) {
			await settingsLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/admin/system-configuration.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to monitoring
		const monitoringLink = this.page
			.locator("nav a")
			.filter({ hasText: /monitor|surveillance|analytics/i })
			.first();
		if ((await monitoringLink.count()) > 0) {
			await monitoringLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/admin/monitoring-dashboard.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ System Admin walkthrough captured");
	}

	async captureAgencyWalkthrough() {
		console.log("🏬 Capturing Agency Admin walkthrough...");

		await this.login("agency");

		// Dashboard overview
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/agency/dashboard-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		// Navigate to portfolio
		const portfolioLink = this.page
			.locator("nav a")
			.filter({ hasText: /properties|propriétés|portfolio/i })
			.first();
		if ((await portfolioLink.count()) > 0) {
			await portfolioLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/agency/portfolio-overview.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to team management
		const teamLink = this.page
			.locator("nav a")
			.filter({ hasText: /team|équipe|staff|personnel/i })
			.first();
		if ((await teamLink.count()) > 0) {
			await teamLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/agency/team-management.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Navigate to CRM
		const crmLink = this.page
			.locator("nav a")
			.filter({ hasText: /client|customer|crm/i })
			.first();
		if ((await crmLink.count()) > 0) {
			await crmLink.click();
			await this.page.waitForLoadState("networkidle");
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/agency/crm-overview.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ Agency Admin walkthrough captured");
	}

	async captureCommonFeatures() {
		console.log("🔄 Capturing common features across roles...");

		// Use renter for navigation demonstration
		await this.login("renter");

		// Navigation system
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/common/navigation-system.png`),
			...SCREENSHOT_CONFIG,
		});

		// Notification center (if visible)
		const notificationIcon = this.page
			.locator('[aria-label*="notification"], [class*="notification"]')
			.first();
		if ((await notificationIcon.count()) > 0) {
			await notificationIcon.click();
			await this.page.waitForTimeout(1000);
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/common/notification-system.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Language selection (if available)
		const languageSelector = this.page
			.locator('[aria-label*="language"], [class*="lang"]')
			.first();
		if ((await languageSelector.count()) > 0) {
			await languageSelector.click();
			await this.page.waitForTimeout(1000);
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/common/language-support.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		console.log("✅ Common features captured");
	}

	async captureMobileViews() {
		console.log("📱 Capturing mobile responsive views...");

		// Set mobile viewport
		await this.page.setViewportSize({ width: 375, height: 812 }); // iPhone X size

		// Capture mobile views for each role
		const roles = ["renter", "finance", "property"];

		for (const role of roles) {
			await this.login(role);
			await this.page.screenshot({
				path: path.resolve(`${SCREENSHOT_DIR}/mobile/${role}-mobile.png`),
				...SCREENSHOT_CONFIG,
			});
		}

		// Set tablet viewport
		await this.page.setViewportSize({ width: 1024, height: 768 }); // iPad size

		// Capture tablet view
		await this.login("finance"); // Use finance for tablet demo
		await this.page.screenshot({
			path: path.resolve(`${SCREENSHOT_DIR}/tablet/tablet-overview.png`),
			...SCREENSHOT_CONFIG,
		});

		console.log("✅ Mobile and tablet views captured");
	}

	async captureAllWalkthroughs() {
		try {
			await this.initialize();

			console.log(
				"🎬 Starting comprehensive role-based walkthrough capture...",
			);

			// Capture each role walkthrough
			await this.captureRenterWalkthrough();
			await this.captureFinanceWalkthrough();
			await this.capturePropertyWalkthrough();
			await this.captureAdminWalkthrough();
			await this.captureAgencyWalkthrough();

			// Capture common features
			await this.captureCommonFeatures();

			// Capture responsive views
			await this.captureMobileViews();

			console.log("🎉 All walkthroughs captured successfully!");
			console.log(`📁 Screenshots saved to: ${path.resolve(SCREENSHOT_DIR)}`);
			console.log(`🎥 Videos saved to: ${path.resolve(VIDEO_DIR)}`);
		} catch (error) {
			console.error("❌ Error during walkthrough capture:", error);
		} finally {
			if (this.browser) {
				await this.browser.close();
			}
		}
	}

	async cleanup() {
		if (this.browser) {
			await this.browser.close();
		}
	}
}

// Run the walkthrough capture
async function main() {
	const capture = new WalkthroughCapture();

	// Handle graceful shutdown
	process.on("SIGINT", async () => {
		console.log("\n🛑 Shutting down gracefully...");
		await capture.cleanup();
		process.exit(0);
	});

	await capture.captureAllWalkthroughs();
}

// Only run if this file is executed directly
if (require.main === module) {
	main().catch(console.error);
}

module.exports = { WalkthroughCapture };
