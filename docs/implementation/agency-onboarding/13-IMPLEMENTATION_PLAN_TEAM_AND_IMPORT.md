# Team Invitation & Bulk Import - Implementation Plan

## Document Overview
**Created**: 2025-10-12
**Purpose**: Actionable implementation plan for completing Team Invitation and Bulk Import features
**Status**: 📋 READY FOR IMPLEMENTATION

**Related Documents**:
- `02-TEAM_INVITATION_FLOW.md` - Team invitation specification
- `03-BULK_IMPORT_SYSTEM.md` - Bulk import specification
- `04-IMPLEMENTATION_ROADMAP.md` - Master roadmap
- `08-IMPLEMENTATION_PROGRESS.md` - Progress tracker

---

## Executive Summary

### Current Implementation Status (as of 2025-10-12)

| Feature | Backend | Frontend | Database | Status |
|---------|---------|----------|----------|--------|
| **Onboarding Progress** | ✅ 100% | ✅ 100% | ✅ Complete | **READY FOR INTEGRATION** |
| **Team Invitations** | ✅ ~80% | ⚠️ ~40% | ✅ Complete | **NEEDS FRONTEND MODAL** |
| **Bulk Import** | ⚠️ ~60% | ⚠️ ~30% | ✅ Complete | **NEEDS FULL IMPLEMENTATION** |

### Key Findings

#### ✅ What's Complete

1. **Onboarding Progress System** (100%)
   - Database migration applied (`20251011000001_add_onboarding_progress.sql`)
   - Complete backend: domain models, repositories, services, API handlers
   - Complete frontend: TypeScript types, service layer, Vue component
   - Full i18n support (English + French)
   - **Ready to integrate with dashboard**

2. **Team Invitation Backend** (~80%)
   - Database migration exists (`20251005000002_team_invitations.sql`)
   - Domain model complete (`internal/modules/user/domain/team_invitation.go`)
   - Repository complete (`internal/modules/user/infrastructure/repositories/team_invitation_repository.go`)
   - Service complete (`internal/modules/user/application/services/team_invitation_service.go`)
   - API handlers exist (`internal/modules/user/interfaces/http/handlers/team_invitation_handler.go`)
   - Email service exists (`internal/modules/user/infrastructure/email/team_invitation_email_service.go`)

3. **Team Invitation Frontend** (~40%)
   - Basic components exist:
     - `InvitationForm.vue` - Simple form (NOT the 4-step wizard specified in doc 02)
     - `InvitationList.vue` - List view
     - `InvitationAccept.vue` - Acceptance view
   - Service layer exists (`teamInvitation.service.ts`)
   - Composable exists (`useTeamInvitations.ts`)
   - Basic TypeScript types exist

4. **Bulk Import Infrastructure** (~60% backend, ~30% frontend)
   - Database migrations exist:
     - `20250913000004_create_bulk_import_tables.sql`
     - `20251005000003_import_management.sql`
   - Some domain models exist (`internal/modules/rental/domain/bulk_import_job.go`)
   - Some gRPC handlers exist (`internal/grpc/services/rental/bulk_import_handler.go`)
   - Some frontend files exist:
     - `import.service.ts`
     - `useImport.ts`
     - `ImportProgress.vue`
     - `ImportView.vue`

#### ⏳ What's Missing

1. **Team Invitation Modal** (4-Step Wizard from Doc 02)
   - ❌ `TeamInvitationModal.vue` - Comprehensive wizard NOT implemented
   - ❌ Step 1: Email input with parsing
   - ❌ Step 2: Role assignment per member
   - ❌ Step 3: Custom message
   - ❌ Step 4: Review & send with success flow
   - Current `InvitationForm.vue` is basic, not the full wizard

2. **Bulk Import Modal** (5-Step Wizard from Doc 03)
   - ❌ `BulkImportModal.vue` - Comprehensive wizard NOT implemented
   - ❌ Step 1: Template download
   - ❌ Step 2: File upload with drag-and-drop
   - ❌ Step 3: Validation preview with issue details
   - ❌ Step 4: Import progress tracking
   - ❌ Step 5: Completion summary
   - Existing files are partial/incomplete

3. **Dashboard Integration**
   - ❌ OnboardingWelcomeBanner not added to dashboard views
   - ❌ CTAs not wired to open modals
   - ❌ Milestone tracking not connected to actions

4. **Testing**
   - ❌ Unit tests for team invitation service
   - ❌ Unit tests for bulk import service
   - ❌ Component tests for modals
   - ❌ E2E tests for complete flows

---

## Implementation Plan

### Phase 1: Complete Team Invitation Modal (Priority: HIGH)

**Estimated Time**: 2-3 days
**Complexity**: Medium
**Dependencies**: None (backend complete)

#### Task 1.1: Create TeamInvitationModal Component
**File**: `frontend/maagi-ui/src/components/team/TeamInvitationModal.vue`
**Specification**: See `02-TEAM_INVITATION_FLOW.md` lines 131-463

**Requirements**:
- 4-step wizard UI with navigation
- Step 1: Email input textarea with comma/newline parsing
- Step 2: Role assignment per invitation with permissions display
- Step 3: Optional custom message textarea
- Step 4: Review screen with send confirmation
- Loading states during API calls
- Success screen with next action buttons
- Full error handling
- Responsive design with Tailwind CSS

**Acceptance Criteria**:
- [ ] Can parse multiple emails (comma or line-separated)
- [ ] Can assign different roles to different invitations
- [ ] Can add optional custom message
- [ ] Shows preview before sending
- [ ] Displays success/error states
- [ ] Updates onboarding milestone on success
- [ ] Provides "Next: Import Data" and "Go to Dashboard" options

**Dependencies**:
- Existing `teamInvitation.service.ts` (✅ Ready)
- Existing `onboardingProgress.service.ts` (✅ Ready)
- Backend API endpoints (✅ Ready)

#### Task 1.2: Add i18n Translations
**Files**:
- `frontend/maagi-ui/src/locales/enhanced/en/team.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/team.json`

**Requirements**:
- Translation keys for all wizard steps
- Role names and permission descriptions
- Success/error messages
- Action button labels

**Acceptance Criteria**:
- [ ] All UI strings use i18n keys
- [ ] English translations complete
- [ ] French translations complete
- [ ] Role names properly translated

#### Task 1.3: Integrate with Dashboard
**File**: `frontend/maagi-ui/src/components/dashboard/OnboardingWelcomeBanner.vue`

**Changes Required**:
- Add modal state management
- Update `navigateToTeamInvitation()` to open modal instead of navigate
- Pass success callback to update milestone
- Refresh progress after modal closes

**Acceptance Criteria**:
- [ ] "Invite your team" CTA opens modal
- [ ] Modal closes on success
- [ ] Onboarding progress updates
- [ ] Banner refreshes to show completion

#### Task 1.4: Create Invitation Acceptance View (if not complete)
**File**: `frontend/maagi-ui/src/views/team/AcceptInvitationView.vue`
**Specification**: See `02-TEAM_INVITATION_FLOW.md` lines 569-763

**Requirements**:
- Token validation
- Show invitation details (role, permissions, inviter)
- User details form (first name, last name)
- Auth method selection (magic link, passkey)
- Account creation
- Success redirect to dashboard

**Acceptance Criteria**:
- [ ] Validates invitation token
- [ ] Shows proper error for invalid/expired tokens
- [ ] Creates user account on acceptance
- [ ] Assigns correct role
- [ ] Redirects to role-appropriate dashboard

---

### Phase 2: Complete Bulk Import System (Priority: HIGH)

**Estimated Time**: 3-4 days
**Complexity**: High
**Dependencies**: None (most infrastructure exists)

#### Task 2.1: Complete Backend Import Services
**Files to Create/Enhance**:
1. `internal/modules/import/application/services/csv_parser.go`
2. `internal/modules/import/application/services/import_validation_service.go`
3. `internal/modules/import/application/services/import_execution_service.go`

**Specification**: See `03-BULK_IMPORT_SYSTEM.md` lines 667-979

**Requirements**:
- CSV parser with header normalization
- Validation service with business rules:
  - Email format validation
  - Required field checks
  - Relationship validation (owner → property → lease)
  - Duplicate detection
- Execution service with async processing
- Progress tracking with websocket/SSE updates
- Error accumulation and reporting

**Acceptance Criteria**:
- [ ] Can parse CSV files with flexible column names
- [ ] Validates all required fields
- [ ] Validates email formats
- [ ] Validates date formats
- [ ] Validates relationships between entities
- [ ] Detects duplicates
- [ ] Executes import in correct order (owners → properties → leases)
- [ ] Tracks progress in real-time
- [ ] Returns detailed error report

#### Task 2.2: Create API Endpoints
**File**: `internal/modules/import/interfaces/http/import_handler.go`

**Required Endpoints**:
```
GET    /api/v1/import/templates/:type
POST   /api/v1/import/validate (multipart/form-data)
POST   /api/v1/import/execute
GET    /api/v1/import/:id/status
GET    /api/v1/import/:id/report
```

**Acceptance Criteria**:
- [ ] Template download endpoint returns CSV templates
- [ ] Validation endpoint accepts multipart uploads
- [ ] Execute endpoint creates import job
- [ ] Status endpoint returns real-time progress
- [ ] Report endpoint returns detailed results

#### Task 2.3: Create BulkImportModal Component
**File**: `frontend/maagi-ui/src/components/import/BulkImportModal.vue`
**Specification**: See `03-BULK_IMPORT_SYSTEM.md` lines 91-588

**Requirements**:
- 5-step wizard UI
- Step 1: Template download with entity type cards
- Step 2: File upload with drag-and-drop
- Step 3: Validation preview with expandable issues
- Step 4: Import progress with real-time updates
- Step 5: Completion summary with success/error counts
- Full error handling
- Responsive design

**Acceptance Criteria**:
- [ ] Can download all 4 CSV templates
- [ ] Drag-and-drop file upload works
- [ ] Shows validation results with issue details
- [ ] Displays real-time import progress
- [ ] Shows completion summary
- [ ] Updates onboarding milestone on success
- [ ] Provides "View Properties" and "Go to Dashboard" actions

#### Task 2.4: Create Import Service
**File**: `frontend/maagi-ui/src/services/import.service.ts`

**Requirements**:
- `downloadTemplate(type)` - Downloads CSV template
- `validateImport(files)` - Uploads and validates files
- `executeImport(validationId)` - Starts import job
- `getImportStatus(importId)` - Polls for progress
- `getImportReport(importId)` - Downloads error report

**Acceptance Criteria**:
- [ ] All API methods implemented
- [ ] Proper error handling
- [ ] Type safety with TypeScript interfaces
- [ ] Snake_case to camelCase normalization

#### Task 2.5: Add i18n Translations
**Files**:
- `frontend/maagi-ui/src/locales/enhanced/en/import.json`
- `frontend/maagi-ui/src/locales/enhanced/fr/import.json`

**Acceptance Criteria**:
- [ ] All UI strings use i18n keys
- [ ] English translations complete
- [ ] French translations complete
- [ ] Entity names properly translated

---

### Phase 3: Dashboard Integration (Priority: HIGH)

**Estimated Time**: 1 day
**Complexity**: Low
**Dependencies**: Phase 1 & 2 complete

#### Task 3.1: Add OnboardingWelcomeBanner to Dashboard
**Files to Modify**:
- Admin dashboard view
- Agency dashboard view
- Property dashboard view

**Requirements**:
- Import OnboardingWelcomeBanner component
- Place at top of dashboard content area
- Ensure proper responsive layout
- Handle visibility based on user's onboarding status

**Acceptance Criteria**:
- [ ] Banner appears on first dashboard visit
- [ ] Banner shows correct milestones based on user type
- [ ] Banner can be dismissed
- [ ] Banner hides when onboarding complete
- [ ] Banner persists across sessions until dismissed

#### Task 3.2: Wire Up CTA Actions
**File**: `frontend/maagi-ui/src/components/dashboard/OnboardingWelcomeBanner.vue`

**Requirements**:
- "Invite your team" → Opens `TeamInvitationModal`
- "Import your data" → Opens `BulkImportModal`
- "Add first owner" → Navigate to owners page
- "Add first property" → Navigate to properties page
- "Add first lease" → Navigate to leases page

**Acceptance Criteria**:
- [ ] All CTAs trigger correct actions
- [ ] Modals open/close properly
- [ ] Navigation works correctly
- [ ] Milestone updates after actions complete

---

### Phase 4: Testing (Priority: MEDIUM)

**Estimated Time**: 2-3 days
**Complexity**: Medium
**Dependencies**: Phase 1, 2, 3 complete

#### Task 4.1: Unit Tests - Backend
**Files to Create**:
- `internal/modules/user/application/services/team_invitation_service_test.go`
- `internal/modules/import/application/services/csv_parser_test.go`
- `internal/modules/import/application/services/import_validation_service_test.go`
- `internal/modules/import/application/services/import_execution_service_test.go`

**Coverage Targets**:
- Team invitation service: >80%
- CSV parser: >90%
- Validation service: >85%
- Execution service: >75%

#### Task 4.2: Unit Tests - Frontend
**Files to Create**:
- `frontend/maagi-ui/src/components/team/__tests__/TeamInvitationModal.spec.ts`
- `frontend/maagi-ui/src/components/import/__tests__/BulkImportModal.spec.ts`
- `frontend/maagi-ui/src/services/__tests__/teamInvitation.service.spec.ts`
- `frontend/maagi-ui/src/services/__tests__/import.service.spec.ts`

**Test Coverage**:
- Email parsing logic
- Role assignment
- File upload handling
- Validation result display
- Progress tracking
- Error handling

#### Task 4.3: E2E Tests
**Files to Create**:
- `frontend/maagi-ui/tests/e2e/onboarding/team-invitation-flow.spec.ts`
- `frontend/maagi-ui/tests/e2e/onboarding/bulk-import-flow.spec.ts`
- `frontend/maagi-ui/tests/e2e/onboarding/complete-onboarding-flow.spec.ts`

**Test Scenarios**:
1. **Team-First Path**:
   - Complete wizard → See team-first dashboard → Invite team → Import data → Success

2. **Solo Path**:
   - Complete wizard → See solo dashboard → Add owner → Add property → Add lease

3. **Migration Path**:
   - Complete wizard → Import data → Review results → Success

4. **Invitation Acceptance**:
   - Receive invitation → Click link → Accept → Create account → Access dashboard

---

## Implementation Timeline

### Week 1: Team Invitation & Dashboard Integration
**Days 1-2**: Build TeamInvitationModal
- Create component structure
- Implement 4-step wizard
- Add i18n translations
- Wire up to existing backend

**Day 3**: Integration
- Add banner to dashboard views
- Wire up CTAs
- Test modal integration
- Update milestone tracking

**Days 4-5**: Invitation Acceptance
- Complete/enhance AcceptInvitationView
- Test acceptance flow end-to-end
- Fix any issues

### Week 2: Bulk Import System
**Days 1-2**: Backend Services
- Complete CSV parser
- Complete validation service
- Complete execution service
- Create API endpoints

**Days 3-4**: Frontend Modal
- Create BulkImportModal component
- Implement 5-step wizard
- Add i18n translations
- Create import service

**Day 5**: Integration & Polish
- Wire up to onboarding CTAs
- Test import flow end-to-end
- Performance optimization

### Week 3: Testing & Deployment
**Days 1-2**: Unit Testing
- Backend unit tests
- Frontend unit tests
- Achieve coverage targets

**Days 3-4**: E2E Testing
- Write E2E test suites
- Run full regression tests
- Fix identified issues

**Day 5**: Deployment Prep
- Code review
- Security review
- Performance testing
- Documentation updates

---

## Success Criteria

### Feature Completion
- [ ] TeamInvitationModal fully implemented per spec
- [ ] BulkImportModal fully implemented per spec
- [ ] OnboardingWelcomeBanner integrated with dashboard
- [ ] All CTAs wired up and functional
- [ ] Milestone tracking working end-to-end

### Quality Metrics
- [ ] Backend unit test coverage >80%
- [ ] Frontend unit test coverage >75%
- [ ] All E2E tests passing
- [ ] No TypeScript errors
- [ ] No console errors in browser
- [ ] All i18n keys defined (EN + FR)

### User Experience
- [ ] Wizard flows are intuitive
- [ ] Loading states provide feedback
- [ ] Error messages are helpful
- [ ] Success states are celebratory
- [ ] Responsive on mobile devices
- [ ] Accessible (WCAG 2.1 AA)

### Performance
- [ ] CSV validation completes in <10s for 1000 records
- [ ] Import execution completes in <2min for 1000 records
- [ ] Dashboard loads in <3s
- [ ] Modal opens instantly (<100ms)
- [ ] No memory leaks

---

## Risk Management

### Technical Risks

**Risk: CSV Import Performance**
- **Mitigation**: Batch processing, background jobs, progress tracking
- **Fallback**: Reduce batch size, add worker capacity

**Risk: Email Delivery Failures**
- **Mitigation**: Use reliable service, retry logic, queue system
- **Fallback**: Manual invitation links, support system

**Risk: Complex State Management in Modals**
- **Mitigation**: Use Pinia for complex state, composables for reusable logic
- **Fallback**: Simplify wizard, reduce steps

### Schedule Risks

**Risk: Backend CSV Processing Takes Longer Than Expected**
- **Mitigation**: Start early, daily progress tracking
- **Fallback**: MVP with basic validation, iterate later

**Risk: E2E Testing Discovers Major Issues**
- **Mitigation**: Test continuously during development
- **Fallback**: Extend timeline, prioritize critical bugs

---

## Resource Requirements

### Team Allocation
- **Backend Developer**: 2 weeks full-time
- **Frontend Developer**: 2 weeks full-time
- **QA Engineer**: 1 week (Week 3)
- **DevOps**: 0.5 week (deployment support)

### Infrastructure
- **Development**: Existing setup sufficient
- **Staging**: Need realistic test data (CSV samples)
- **Production**: Email service configured

### Tools & Services
- Email service (SendGrid/AWS SES) - Already configured ✅
- CSV sample datasets - Need to create
- Testing tools - Already have Vitest + Playwright ✅

---

## Next Actions (Immediate)

### Day 1 (Today):
1. **Morning**:
   - [ ] Create `TeamInvitationModal.vue` component skeleton
   - [ ] Set up 4-step wizard structure
   - [ ] Add i18n translation files (en/fr)

2. **Afternoon**:
   - [ ] Implement Step 1: Email input with parsing
   - [ ] Implement Step 2: Role assignment UI
   - [ ] Test basic flow

### Day 2 (Tomorrow):
1. **Morning**:
   - [ ] Implement Step 3: Custom message
   - [ ] Implement Step 4: Review & send
   - [ ] Add success/error states

2. **Afternoon**:
   - [ ] Wire up to backend API
   - [ ] Test with real API calls
   - [ ] Integrate with onboarding milestone update

### Day 3:
- [ ] Add TeamInvitationModal to dashboard
- [ ] Wire up "Invite team" CTA
- [ ] Test complete flow end-to-end
- [ ] Fix any integration issues

---

## File Checklist

### Files to Create
- [ ] `frontend/maagi-ui/src/components/team/TeamInvitationModal.vue`
- [ ] `frontend/maagi-ui/src/components/import/BulkImportModal.vue`
- [ ] `frontend/maagi-ui/src/services/import.service.ts` (enhance existing)
- [ ] `frontend/maagi-ui/src/locales/enhanced/en/team.json` (enhance)
- [ ] `frontend/maagi-ui/src/locales/enhanced/fr/team.json` (enhance)
- [ ] `frontend/maagi-ui/src/locales/enhanced/en/import.json` (new)
- [ ] `frontend/maagi-ui/src/locales/enhanced/fr/import.json` (new)
- [ ] `internal/modules/import/application/services/*.go` (complete suite)
- [ ] `internal/modules/import/interfaces/http/import_handler.go`

### Files to Modify
- [ ] `frontend/maagi-ui/src/components/dashboard/OnboardingWelcomeBanner.vue` (add modal state)
- [ ] Admin/Agency/Property dashboard views (add banner)
- [ ] `cmd/api/main.go` (register import routes)

### Files Already Complete ✅
- `internal/modules/user/domain/onboarding_progress.go`
- `internal/modules/user/infrastructure/repositories/onboarding_progress_repository.go`
- `internal/modules/user/application/services/onboarding_progress_service.go`
- `internal/modules/user/presentation/handlers/onboarding_progress_handler.go`
- `internal/modules/user/domain/team_invitation.go`
- `internal/modules/user/infrastructure/repositories/team_invitation_repository.go`
- `internal/modules/user/application/services/team_invitation_service.go`
- `frontend/maagi-ui/src/services/onboardingProgress.service.ts`
- `frontend/maagi-ui/src/components/dashboard/OnboardingWelcomeBanner.vue`
- Database migrations for all features

---

## Communication Plan

### Daily Standups
- **Time**: 9:00 AM
- **Duration**: 15 minutes
- **Attendees**: Backend dev, Frontend dev, QA (from Week 3)
- **Format**: What I did yesterday, what I'm doing today, blockers

### Weekly Review
- **Time**: Friday 4:00 PM
- **Duration**: 30 minutes
- **Attendees**: Full team + stakeholders
- **Format**: Demo completed features, discuss next week's priorities

### Slack Channel
- **Channel**: `#onboarding-v2`
- **Purpose**: Daily updates, quick questions, blocker resolution
- **Response Time**: <2 hours during business hours

---

## Documentation Updates Needed

After implementation complete:
- [ ] Update `08-IMPLEMENTATION_PROGRESS.md` with completion status
- [ ] Update `README.md` with new features
- [ ] Create user guide for team invitations
- [ ] Create user guide for bulk import
- [ ] Update API documentation
- [ ] Create video tutorials (optional)

---

## Conclusion

This implementation plan provides a clear roadmap to complete the Team Invitation and Bulk Import features. With the onboarding progress system already 100% complete and the team invitation backend ~80% complete, we have a strong foundation to build upon.

**Estimated Total Time**: 3 weeks
**Priority**: HIGH
**Complexity**: Medium-High
**Risk Level**: Low-Medium

**Key Success Factors**:
1. Leveraging existing backend infrastructure
2. Clear specification documents to follow
3. Strong foundation with onboarding progress system
4. Comprehensive testing strategy
5. Daily progress tracking

**Ready to Begin**: ✅ YES

---

**Document Version**: 1.0
**Last Updated**: 2025-10-12
**Status**: READY FOR IMPLEMENTATION
**Approved By**: Pending
