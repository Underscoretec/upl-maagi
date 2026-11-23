# MAAGI Roles and Permissions Guide

## Table of Contents
- [Overview](#overview)
- [Role Hierarchy](#role-hierarchy)
- [Detailed Role Descriptions](#detailed-role-descriptions)
- [Permission Matrix](#permission-matrix)
- [Use Cases and Scenarios](#use-cases-and-scenarios)
- [Account Creation and Assignment](#account-creation-and-assignment)
- [Security Considerations](#security-considerations)
- [Frequently Asked Questions](#frequently-asked-questions)

---

## Overview

The MAAGI Real Estate Management System implements a robust Role-Based Access Control (RBAC) system designed to accommodate the diverse needs of property management organizations. Our permission system ensures that users have access to exactly the features and data they need to perform their duties effectively while maintaining security and data integrity.

### Key Principles
- **Least Privilege**: Users receive only the minimum permissions necessary for their role
- **Tenant Isolation**: All permissions are scoped to the tenant (agency) level
- **Hierarchical Access**: Higher roles inherit permissions from lower roles where appropriate
- **Audit Trail**: All permission-based actions are logged for compliance

---

## Role Hierarchy

```
System Administrator
        ↓
Property Manager (Agency Admin)
        ↓
Real Estate Agent
        ↓
Property Owner
        ↓
Tenant/Renter (Future Implementation)
```

---

## Detailed Role Descriptions

### 1. System Administrator
**Role Code**: `system_admin`  
**Primary Purpose**: Complete system oversight and administration

**Key Responsibilities**:
- Full system configuration and maintenance
- User and role management across all tenants
- System-wide reporting and analytics
- Security and compliance management
- Database maintenance and backups
- Multi-tenant administration

**Typical Users**:
- MAAGI platform administrators
- Technical support team leads
- System maintenance personnel

**Access Level**: FULL SYSTEM ACCESS

---

### 2. Property Manager (Agency Admin)
**Role Code**: `property_manager`  
**Primary Purpose**: Comprehensive property and tenant management within their agency

**Key Responsibilities**:
- Create and manage property listings
- Oversee financial transactions and reporting
- Manage maintenance requests and work orders
- Generate agency-level reports
- Coordinate with property owners and tenants
- Manage agency staff (agents)

**Typical Users**:
- Property management company executives
- Agency branch managers
- Senior property managers
- Operations managers

**Access Level**: FULL AGENCY ACCESS (within their tenant scope)

---

### 3. Real Estate Agent
**Role Code**: `agent`  
**Primary Purpose**: Property listing creation and basic management

**Key Responsibilities**:
- Create and update property listings
- Upload property documents and images
- View maintenance requests
- Process basic financial transactions
- Assist property owners with inquiries
- Schedule property viewings

**Typical Users**:
- Licensed real estate agents
- Property listing specialists
- Leasing consultants
- Junior property managers

**Access Level**: LIMITED MANAGEMENT ACCESS

---

### 4. Property Owner
**Role Code**: `property_owner`  
**Primary Purpose**: Monitor and manage their own properties

**Key Responsibilities**:
- View their property listings and status
- Access financial reports for their properties
- Submit maintenance requests
- View rental income and expense reports
- Download property-related documents
- Communicate with property managers

**Typical Users**:
- Individual property owners
- Investment property holders
- Landlords
- Real estate investors

**Access Level**: READ-ONLY ACCESS (with limited create for maintenance requests)

---

## Permission Matrix

### Resource-Based Permissions

| Resource | Action | System Admin | Property Manager | Agent | Property Owner |
|----------|--------|--------------|------------------|-------|----------------|
| **Users** | | | | | |
| | Create | ✅ | ❌ | ❌ | ❌ |
| | Read | ✅ | ❌ | ❌ | ❌ |
| | Update | ✅ | ❌ | ❌ | ❌ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Roles** | | | | | |
| | Create | ✅ | ❌ | ❌ | ❌ |
| | Read | ✅ | ❌ | ❌ | ❌ |
| | Update | ✅ | ❌ | ❌ | ❌ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Properties** | | | | | |
| | Create | ✅ | ✅ | ❌ | ❌ |
| | Read | ✅ | ✅ | ✅ | ✅ |
| | Update | ✅ | ✅ | ❌ | ❌ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Listings** | | | | | |
| | Create | ✅ | ✅ | ✅ | ❌ |
| | Read | ✅ | ✅ | ✅ | ✅ |
| | Update | ✅ | ✅ | ✅ | ❌ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Financial** | | | | | |
| | Create | ✅ | ✅ | ✅ | ❌ |
| | Read | ✅ | ✅ | ✅ | ✅ |
| | Update | ✅ | ✅ | ❌ | ❌ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Maintenance** | | | | | |
| | Create | ✅ | ✅ | ❌ | ✅ |
| | Read | ✅ | ✅ | ✅ | ✅ |
| | Update | ✅ | ✅ | ❌ | ❌ |
| | Delete | ❌ | ❌ | ❌ | ❌ |
| **Documents** | | | | | |
| | Upload | ✅ | ✅ | ✅ | ❌ |
| | Read | ✅ | ✅ | ✅ | ✅ |
| | Delete | ✅ | ❌ | ❌ | ❌ |
| **Reports** | | | | | |
| | View | ✅ | ✅ | ❌ | ✅ |
| | Generate | ✅ | ✅ | ❌ | ❌ |
| | Export | ✅ | ✅ | ❌ | ✅ |
| **System** | | | | | |
| | Admin | ✅ | ❌ | ❌ | ❌ |

### Feature Access by Role

| Feature | System Admin | Property Manager | Agent | Property Owner |
|---------|--------------|------------------|-------|----------------|
| Dashboard | Full Analytics | Agency Analytics | Basic Stats | Property Stats |
| User Management | ✅ All Users | ❌ | ❌ | ❌ |
| Property Management | ✅ All Properties | ✅ Agency Properties | 👁️ View Only | 👁️ Own Properties |
| Financial Management | ✅ Full Access | ✅ Agency Finances | 👁️ View Transactions | 👁️ Own Finances |
| Maintenance Tracking | ✅ Full Access | ✅ Manage Requests | 👁️ View Requests | ✅ Submit Requests |
| Document Management | ✅ Full Access | ✅ Upload/Manage | ✅ Upload | 👁️ View/Download |
| Reporting Suite | ✅ System Reports | ✅ Agency Reports | ❌ | 👁️ Own Reports |
| Settings & Configuration | ✅ System Settings | ✅ Agency Settings | ❌ | 👁️ Profile Only |
| Audit Logs | ✅ Full Logs | ✅ Agency Logs | ❌ | ❌ |
| API Access | ✅ Full API | ✅ Limited API | ❌ | ❌ |

---

## Use Cases and Scenarios

### Scenario 1: New Property Listing
**Actor**: Real Estate Agent

1. Agent logs into MAAGI system
2. Navigates to Properties → Create New Listing
3. Fills in property details and uploads photos
4. Saves listing as draft or publishes
5. Property becomes visible to authorized users

**Permissions Used**: 
- `listings:create`
- `documents:upload`
- `properties:read`

---

### Scenario 2: Monthly Financial Report
**Actor**: Property Manager

1. Manager accesses Reports section
2. Selects "Monthly Financial Summary"
3. Filters by date range and properties
4. Reviews income, expenses, and net profit
5. Exports report as PDF for property owners

**Permissions Used**:
- `reports:view`
- `financial:read`
- `properties:read`

---

### Scenario 3: Maintenance Request Submission
**Actor**: Property Owner

1. Owner logs into their account
2. Selects their property from dashboard
3. Clicks "Submit Maintenance Request"
4. Describes issue and uploads photos
5. Tracks request status

**Permissions Used**:
- `maintenance:create`
- `maintenance:read`
- `documents:upload`
- `properties:read` (own properties only)

---

## Account Creation and Assignment

### Role Assignment Process

1. **System Admin Creates Agency**
   - Sets up tenant/agency in system
   - Assigns Property Manager role to agency admin

2. **Property Manager Invites Team**
   - Adds agents with `agent` role
   - Can modify agent permissions within agency scope

3. **Property Owners Self-Register**
   - Sign up through public portal
   - Automatically assigned `property_owner` role
   - Must be approved by Property Manager

4. **Bulk User Import**
   - System Admin can import users via CSV
   - Roles assigned based on import template

### Default Credentials

For demo/testing purposes, the system includes pre-seeded users:

| Email | Role | Default Password |
|-------|------|------------------|
| admin@maagi-demo.com | System Admin | password123 |
| manager@maagi-demo.com | Property Manager | password123 |
| amadou.diop@example.com | Property Owner | password123 |
| ibrahima.ndiaye@maagi-demo.com | Agent | password123 |

**⚠️ Important**: Change default passwords immediately in production!

---

## Security Considerations

### Best Practices

1. **Regular Permission Audits**
   - Review user roles quarterly
   - Remove unnecessary permissions
   - Deactivate inactive accounts

2. **Principle of Least Privilege**
   - Assign minimum required permissions
   - Use time-limited elevated access when needed
   - Document permission changes

3. **Multi-Factor Authentication**
   - Required for System Admin accounts
   - Recommended for Property Managers
   - Available for all users

4. **Session Management**
   - Automatic timeout after 30 minutes of inactivity
   - Forced re-authentication for sensitive operations
   - Single session per user (configurable)

5. **Audit Logging**
   - Comprehensive user activity tracking system implemented
   - All user actions, resource access, and system interactions logged
   - Failed access attempts and security events recorded
   - Activity categorization by type, severity, and risk level
   - Detailed audit trails with before/after state tracking
   - Regular audit log reviews and compliance reporting available

### Permission Escalation

Users requiring temporary elevated permissions must:
1. Submit request with justification
2. Receive approval from supervisor
3. Have time-limited access granted
4. Actions logged for audit

---

## Frequently Asked Questions

### Q1: Can a user have multiple roles?
**A**: Yes, users can be assigned multiple roles. Their effective permissions will be the union of all assigned roles.

### Q2: Can permissions be customized per user?
**A**: While the system is primarily role-based, System Administrators can create custom roles with specific permission sets for unique requirements.

### Q3: How are permissions inherited in a property hierarchy?
**A**: Permissions are typically inherited downward. For example, access to a property grants access to its units, but not vice versa.

### Q4: What happens when a user's role is changed?
**A**: Permission changes take effect immediately upon the next authentication or page refresh. Active sessions may need to re-authenticate.

### Q5: Can property owners manage their own agents?
**A**: No, property owners cannot directly manage agents. They must work through their assigned Property Manager for agent-related requests.

### Q6: How do I request additional permissions?
**A**: Contact your Property Manager or System Administrator with:
- Specific permissions needed
- Business justification
- Duration required

### Q7: Are permissions different for different property types?
**A**: The base permissions remain the same, but some property types may have additional feature-specific permissions (e.g., commercial vs. residential).

### Q8: Can I delegate my permissions to another user?
**A**: No, permissions cannot be delegated. If someone needs access, they must be granted appropriate roles by an administrator.

---

## Contact and Support

For questions about roles and permissions:
- **Technical Issues**: Contact System Administrator
- **Permission Requests**: Contact your Property Manager
- **Security Concerns**: Email security@maagi.com
- **Training**: Access our online training portal at docs.maagi.com

---

## Appendix: Permission Codes Reference

### Action Codes
- `create`: Create new resources
- `read`: View resources
- `update`: Modify existing resources
- `delete`: Remove resources
- `view`: Read-only access to reports/analytics
- `upload`: Add documents/files
- `admin`: System administration functions

### Resource Codes
- `users`: User accounts
- `roles`: Role definitions
- `properties`: Property records
- `listings`: Property listings
- `financial`: Financial transactions and records
- `maintenance`: Maintenance requests and work orders
- `documents`: Files and documents
- `reports`: Analytics and reporting
- `system`: System configuration

### Scope Codes
- `tenant`: Limited to user's agency/tenant
- `own`: Limited to user's own resources
- `global`: System-wide access (System Admin only)

---

*Last Updated: January 2025*  
*Version: 1.0*  
*Document ID: MAAGI-RBAC-001*