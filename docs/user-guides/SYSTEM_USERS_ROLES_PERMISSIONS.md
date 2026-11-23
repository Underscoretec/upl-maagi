# MAAGI System Users, Roles, and Permissions Documentation

**Generated Date**: 2025-09-09  
**Organization**: MAAGI Demo Company (tenant_id: 550e8400-e29b-41d4-a716-446655440001)  
**Default Password**: All demo users use the password: `Test@123456`

## 📋 Executive Summary

This document provides a comprehensive overview of all users currently configured in the MAAGI system, their assigned roles, and associated permissions. The system uses a multi-tenant architecture where `tenant_id` refers to the organization identifier, while individual users can have different roles within that organization.

## 👥 System Users

### Complete User List

| Email | Name | User Type | Role | Phone | Status | Language | Description |
|-------|------|-----------|------|-------|--------|----------|-------------|
| **admin@maagi-demo.com** | Admin User | `system_admin` | System Admin | +221771234567 | Active | FR | Full system administration privileges |
| **manager@maagi-demo.com** | Property Manager | `agency_admin` | Property Manager | +221771234568 | Active | FR | Manages properties and listings |
| **amadou.diop@example.com** | Amadou Diop | `owner` | Property Owner | +221771234569 | Active | FR | Individual property owner |
| **fatou.sall@example.com** | Fatou Sall | `owner` | Property Owner | +221771234570 | Active | FR | Individual property owner |
| **ousmane.ba@example.com** | Ousmane Ba | `owner` | Property Owner | +221771234571 | Active | FR | Individual property owner |
| **ibrahima.ndiaye@maagi-demo.com** | Ibrahima Ndiaye | `agent` | Real Estate Agent | +221771234572 | Active | FR | Creates and manages listings |
| **awa.cisse@maagi-demo.com** | Awa Cisse | `agent` | Real Estate Agent | +221771234573 | Active | FR | Creates and manages listings |
| **finance@maagi-demo.com** | Finance Manager | `finance_manager` | Finance Manager | - | Active | FR | Manages financial operations |
| **tenant01@maagi-demo.com** | Tenant User 01 | `tenant`/`renter` | Tenant/Renter | - | Active | FR | Renter with self-service access |
| **tenant02@maagi-demo.com** | Tenant User 02 | `tenant`/`renter` | Tenant/Renter | - | Active | FR | Renter with self-service access |

## 🎭 System Roles

### Role Definitions

| Role Name | Slug | Description | User Count | System Role |
|-----------|------|-------------|------------|-------------|
| **System Admin** | `system_admin` | Full system access and administration privileges | 1 | No |
| **Property Manager** | `property_manager` | Manage properties and listings | 1 | No |
| **Property Owner** | `property_owner` | View own properties and related information | 3 | No |
| **Real Estate Agent** | `agent` | Create and manage property listings | 2 | No |
| **Finance Manager** | `finance_manager` | Manage financial operations and reports | 1 | No |
| **Agency Administrator** | `agency_admin` | Agency-level administration | 0 | No |
| **Tenant/Renter** | `tenant` | Tenant self-service portal access | 2 | No |

## 🔐 Permissions Matrix

### Permission Categories and Access Levels

| Permission Category | Permission | System Admin | Property Manager | Property Owner | Agent | Finance Manager | Tenant |
|-------------------|------------|--------------|------------------|----------------|-------|-----------------|--------|
| **User Management** | | | | | | | |
| Create Users | `users:create` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Read Users | `users:read` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Update Users | `users:update` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Delete Users | `users:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Property Management** | | | | | | | |
| Create Properties | `properties:create` | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Read Properties | `properties:read` | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| Update Properties | `properties:update` | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Delete Properties | `properties:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Listing Management** | | | | | | | |
| Create Listings | `listings:create` | ✅ | ✅ | ❌ | ✅ | ❌ | ❌ |
| Read Listings | `listings:read` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Update Listings | `listings:update` | ✅ | ✅ | ❌ | ✅ | ❌ | ❌ |
| Delete Listings | `listings:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Financial Management** | | | | | | | |
| Create Financial | `financial:create` | ✅ | ✅ | ❌ | ✅ | ✅ | ❌ |
| Read Financial | `financial:read` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅* |
| Update Financial | `financial:update` | ✅ | ✅ | ❌ | ❌ | ✅ | ❌ |
| Delete Financial | `financial:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Maintenance Management** | | | | | | | |
| Create Maintenance | `maintenance:create` | ✅ | ✅ | ✅ | ❌ | ❌ | ✅ |
| Read Maintenance | `maintenance:read` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅* |
| Update Maintenance | `maintenance:update` | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| **Document Management** | | | | | | | |
| Upload Documents | `documents:upload` | ✅ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Read Documents | `documents:read` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅* |
| Delete Documents | `documents:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Role Management** | | | | | | | |
| Create Roles | `roles:create` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Read Roles | `roles:read` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Update Roles | `roles:update` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| Delete Roles | `roles:delete` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **System Operations** | | | | | | | |
| System Admin | `system:admin` | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |
| View Reports | `reports:view` | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ |

*\* Limited to own data only*

## 🏢 User Type Definitions

### Organization Roles (Agency Staff)
- **`system_admin`**: Platform-wide administration, user management, system configuration
- **`agency_admin`**: Agency-level administration, manages entire agency operations
- **`property_manager`**: Manages properties, listings, and tenant relationships
- **`finance_manager`**: Handles financial operations, payments, and reporting
- **`agent`**: Sales and leasing activities, property listings

### External Users
- **`owner`**: Property owners with limited access to their properties
- **`tenant`/`renter`**: Renters with self-service portal access

## 📊 Role Distribution

| User Type | Count | Percentage |
|-----------|-------|------------|
| System Admin | 1 | 10% |
| Agency Admin/Property Manager | 1 | 10% |
| Finance Manager | 1 | 10% |
| Property Owners | 3 | 30% |
| Real Estate Agents | 2 | 20% |
| Tenants/Renters | 2 | 20% |
| **Total Users** | **10** | **100%** |

## 🔑 Access Patterns

### 1. **System Administrator Pattern**
- Full CRUD on all resources
- System configuration access
- Cross-tenant visibility (if multi-tenant enabled)
- User and role management

### 2. **Agency Management Pattern** 
- Property and listing management
- Financial operations (create, read, update)
- Maintenance coordination
- Document management
- Report generation

### 3. **Property Owner Pattern**
- Read-only access to own properties
- View financial summaries
- Create maintenance requests
- View reports related to their properties

### 4. **Agent Pattern**
- Create and manage listings
- View properties and financial data
- Upload documents
- Limited financial operations

### 5. **Tenant/Renter Pattern**
- Self-service portal only
- View own lease and documents
- Submit maintenance requests
- Make payments
- View own financial records

## 🛡️ Security Considerations

### Password Policy
- Default password: `Test@123456` (must be changed on first login in production)
- Password hash: bcrypt with cost factor 10
- All passwords are hashed using: `$2a$10$zifeN0MAZLRa5HlARnVba.JV45xyaBiWwnSe28rigocoIBvrV.oL.`

### Multi-Tenant Isolation
- All users belong to tenant: `550e8400-e29b-41d4-a716-446655440001` (MAAGI Demo Company)
- Data isolation enforced at database level
- Role-based access control (RBAC) within tenant

### Session Management
- Email verification status tracked
- Last login timestamp maintained
- Preferred language settings (French/English)

## 📝 Notes and Recommendations

1. **Production Deployment**: Change all default passwords before production deployment
2. **Role Expansion**: Consider adding roles for:
   - Legal Assistant (for contract management)
   - Works Manager (for maintenance coordination)
   - Agency Owner (strategic oversight)
3. **Permission Granularity**: Current permissions could be expanded to include:
   - Approval workflows
   - Delegation capabilities
   - Time-based restrictions
4. **Audit Trail**: All user actions should be logged for compliance

## 🔄 User Lifecycle States

| Status | Description | Can Login | Visible in UI |
|--------|-------------|-----------|---------------|
| `active` | Normal operational state | ✅ | ✅ |
| `inactive` | Temporarily disabled | ❌ | ✅ |
| `suspended` | Policy violation | ❌ | ⚠️ |
| `deleted` | Soft deleted | ❌ | ❌ |

## 📈 Future Enhancements

1. **Two-Factor Authentication (2FA)** for high-privilege roles
2. **Single Sign-On (SSO)** integration
3. **Dynamic permission assignment** based on context
4. **Temporary permission elevation** for specific tasks
5. **Role hierarchy** with inheritance
6. **Custom role creation** interface

---

*This document represents the current state of users, roles, and permissions in the MAAGI system as configured in the database migrations. Regular audits should be performed to ensure alignment with business requirements and security policies.*