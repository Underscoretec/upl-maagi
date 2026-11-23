# Agency Onboarding - Implementation Roadmap

## Overview
Master implementation plan coordinating all agency onboarding features: personalized dashboard, team invitations, and bulk import system. This document provides the overall timeline, dependencies, resource allocation, and deployment strategy.

## Related Documents
- `01-DASHBOARD_PERSONALIZATION.md` - First-time dashboard experience
- `02-TEAM_INVITATION_FLOW.md` - Team building and invitation system
- `03-BULK_IMPORT_SYSTEM.md` - CSV-based bulk data import
- `05-SIGN_IN_PAGE_ENHANCEMENT.md` - Multi-method authentication (Magic Link, Passkey, Password)
- `06-CORRECTIONS_SUMMARY.md` - API naming conventions and architectural corrections

## Related Proposal
Reference: `docs/proposals/agency-onboarding/13-AGENCY_ONBOARDING_FINAL_V2.md`

---

## Implementation Timeline: 3 Weeks

### Week 1: Foundation & Team Features
**Days 1-2: Backend Foundation**
- ✅ Magic link authentication (already complete)
- ✅ 3-step wizard setup (already complete)
- 🔨 Enhanced sign-in page (magic link, passkey, password)
- 🔨 Onboarding progress tracking database schema
- 🔨 Team invitations database schema
- 🔨 Domain models for onboarding and invitations
- 🔨 Repositories and application services
- 🔨 API endpoints (use `/api/v1/users/invitations/*`)

**Days 3-5: Frontend Core**
- 🔨 Dashboard personalization components
- 🔨 useOnboarding composable
- 🔨 Team invitation modal
- 🔨 Invitation acceptance page
- 🔨 Integration with wizard completion

**IMPORTANT**: Use `/api/v1/users/invitations/*` NOT `/api/v1/teams/invitations/*` (See: `06-CORRECTIONS_SUMMARY.md`)

### Week 2: Bulk Import & Integration
**Days 1-2: Import Backend**
- 🔨 CSV parser service
- 🔨 Validation engine
- 🔨 Import execution service
- 🔨 Import job tracking
- 🔨 API endpoints for upload/validate/execute

**Days 3-4: Import Frontend**
- 🔨 Bulk import modal
- 🔨 File upload with drag-and-drop
- 🔨 Validation preview UI
- 🔨 Progress tracking UI
- 🔨 Import service integration

**Day 5: Testing & Integration**
- 🔨 Unit tests (backend & frontend)
- 🔨 Integration tests
- 🔨 E2E test suite
- 🔨 Bug fixes

### Week 3: Polish, Testing & Deployment
**Days 1-2: Full System Testing**
- 🔨 End-to-end workflow testing
- 🔨 Role-based permission testing
- 🔨 Performance testing (import large datasets)
- 🔨 Cross-browser testing
- 🔨 Mobile responsiveness validation

**Days 3-4: Documentation & Finalization**
- 🔨 User documentation
- 🔨 Video tutorials (optional)
- 🔨 Admin documentation
- 🔨 API documentation updates
- 🔨 Final bug fixes and polish

**Day 5: Deployment & Launch**
- 🔨 Feature flag setup
- 🔨 Gradual rollout (10% → 50% → 100%)
- 🔨 Monitoring and alerts
- 🔨 Launch announcement
- 🚀 **GO LIVE!**

---

## Feature Dependencies

### Critical Path
```
Wizard Setup (✅ Complete)
↓
Onboarding Progress Tracking (Week 1)
↓
┌─────────────────┬──────────────────┐
│                 │                  │
Dashboard         Team               Bulk Import
Personalization   Invitations        System
(Week 1)          (Week 1)          (Week 2)
│                 │                  │
└─────────────────┴──────────────────┘
                  ↓
            Integration Testing
                (Week 2)
                  ↓
              Deployment
               (Week 3)
```

### Inter-Feature Dependencies

**Dashboard Personalization depends on:**
- ✅ User authentication (magic link)
- ✅ Wizard completion
- 🔨 Onboarding progress table
- 🔨 Team invitation status (soft dependency)

**Team Invitations depends on:**
- ✅ User authentication
- ✅ Role-based access control (RBAC) system
- 🔨 Email service (already exists)
- 🔨 Onboarding progress (for milestone tracking)

**Bulk Import depends on:**
- ✅ User authentication
- ✅ Owner/Property/Lease domain models (already exist)
- 🔨 File upload infrastructure
- 🔨 Background job processing

---

## Resource Allocation

### Backend Team (2 developers)
**Week 1:**
- Dev 1: Onboarding progress tracking + API endpoints
- Dev 2: Team invitation system + email integration

**Week 2:**
- Dev 1: CSV parser + validation engine
- Dev 2: Import execution + job tracking

**Week 3:**
- Both: Testing, bug fixes, deployment support

### Frontend Team (2 developers)
**Week 1:**
- Dev 1: Dashboard personalization + onboarding banner
- Dev 2: Team invitation modal + acceptance page

**Week 2:**
- Dev 1: Bulk import modal + file upload
- Dev 2: Validation preview + progress tracking

**Week 3:**
- Both: E2E testing, polish, bug fixes

### QA/Testing (1 tester)
**Week 1:** Review specifications, prepare test plans
**Week 2:** Integration testing, exploratory testing
**Week 3:** Full regression testing, sign-off

### DevOps (0.5 allocation)
**Throughout:** Database migrations, feature flags, deployment pipeline, monitoring setup

---

## Database Schema Changes

### Migration Order
```sql
-- 1. Week 1, Day 1: Onboarding Progress
20251011000001_add_onboarding_progress.sql
  └─ Creates: user_management.onboarding_progress

-- 2. Week 1, Day 2: Team Invitations
20251011000002_add_team_invitations.sql
  └─ Creates: user_management.team_invitations

-- 3. Week 2, Day 1: Import System
20251011000003_add_import_tables.sql
  └─ Creates: import_management.import_jobs
  └─ Creates: import_management.validation_results
```

### Schema Size Estimates
- `onboarding_progress`: ~1KB per user, 10K users = 10MB
- `team_invitations`: ~2KB per invitation, 50K invitations = 100MB
- `import_jobs`: ~5KB per job, 5K jobs = 25MB
- `validation_results`: ~10KB per validation (temporary, 1-hour TTL)

### Index Strategy
- All foreign keys indexed
- Status columns indexed for filtering
- Email columns indexed for lookups
- Created_at indexed for time-based queries

---

## API Endpoints Summary

### Onboarding Progress
```
GET    /api/v1/users/me/onboarding-progress
PATCH  /api/v1/users/me/onboarding-progress
POST   /api/v1/users/me/onboarding-progress/dismiss
POST   /api/v1/users/me/onboarding-progress/complete
```

### Team Invitations
```
POST   /api/v1/users/invitations/bulk
GET    /api/v1/users/invitations/pending
DELETE /api/v1/users/invitations/:id
POST   /api/v1/users/invitations/:id/resend
GET    /api/v1/users/invitations/validate?token=xxx (public)
POST   /api/v1/users/invitations/accept (public)
```

### Bulk Import
```
GET    /api/v1/import/templates/:type
POST   /api/v1/import/validate (multipart/form-data)
POST   /api/v1/import/execute
GET    /api/v1/import/:id/status
GET    /api/v1/import/:id/report
```

---

## Testing Strategy

### Unit Tests (Target: >80% coverage)
**Backend:**
- Domain model business logic
- Validation rules
- CSV parsing
- Repository operations

**Frontend:**
- Component rendering
- User interactions
- Composable logic
- Service methods

### Integration Tests
**Backend:**
- API endpoint flows
- Database transactions
- Email sending
- File processing

**Frontend:**
- Component integration
- Store mutations
- Router navigation
- API service calls

### E2E Tests (Critical User Journeys)
1. **Team-First Path** (Priority: High)
   - Complete wizard → Land on team-first dashboard → Invite team → Import data → Success

2. **Solo Path** (Priority: High)
   - Complete wizard → Land on solo dashboard → Add owner → Add property → Add lease

3. **Migration Path** (Priority: Medium)
   - Complete wizard → Import data → Review results → Success

4. **Invitation Acceptance** (Priority: High)
   - Receive invitation → Click link → Accept → Create account → Access dashboard

### Performance Testing
- Dashboard load time: <3s
- CSV validation: <10s for 1000 records
- Import execution: <2min for 1000 records
- File upload: <30s for 10MB file

---

## Feature Flags & Rollout Strategy

### Feature Flags
```json
{
  "onboarding_personalization_enabled": false,
  "team_invitations_enabled": false,
  "bulk_import_enabled": false,
  "onboarding_v2_full_rollout": false
}
```

### Rollout Phases

**Phase 1: Internal Testing (Week 3, Day 1)**
- Enable for internal test tenants only
- 5-10 test users
- Full feature access
- Intensive monitoring

**Phase 2: Beta Testing (Week 3, Day 2)**
- Enable for 10% of new signups
- ~50-100 users
- Feedback collection
- Bug fixes

**Phase 3: Partial Rollout (Week 3, Day 3)**
- Enable for 50% of new signups
- Monitor key metrics
- Performance validation

**Phase 4: Full Rollout (Week 3, Day 4-5)**
- Enable for 100% of new signups
- Announce to existing users
- Success monitoring

### Rollback Plan
If critical issues detected:
1. Immediately disable feature flags
2. Users fall back to simplified onboarding
3. No data loss (all tables support graceful degradation)
4. Fix issues and re-enable gradually

---

## Monitoring & Success Metrics

### Technical Metrics
**Performance:**
- API response times (p50, p95, p99)
- Database query performance
- Import job completion time
- File upload throughput

**Reliability:**
- Error rates by endpoint
- Failed import jobs
- Email delivery failures
- Background job failures

**System Health:**
- Database connection pool usage
- Memory usage during imports
- CPU usage during CSV processing
- Disk usage for uploaded files

### Product Metrics
**Onboarding Completion:**
- % of users who complete wizard
- % who see personalized dashboard
- % who dismiss onboarding early
- Average time to complete onboarding

**Team Invitations:**
- % of team-first users who send invitations
- Average number of invitations sent
- Invitation acceptance rate
- Time to first invitation sent

**Bulk Import:**
- % of migration users who attempt import
- Import success rate
- Average records per import
- Most common validation errors

### Business Metrics
**Retention:**
- 7-day retention by onboarding path
- 30-day retention by onboarding path
- Feature adoption rate

**Engagement:**
- Time to first property added
- Time to first team member invited
- Active users per tenant

**Growth:**
- Signup conversion rate (wizard → active use)
- Viral coefficient (invitations → new signups)
- Customer satisfaction (NPS/CSAT)

---

## Risk Management

### Technical Risks

**Risk: CSV Import Performance Degradation**
- **Likelihood:** Medium
- **Impact:** High
- **Mitigation:**
  - Batch processing with progress tracking
  - File size limits (10MB per file)
  - Background job processing
  - Database transaction batching
- **Contingency:** Implement chunked processing, increase worker capacity

**Risk: Email Delivery Failures**
- **Likelihood:** Low
- **Impact:** Medium
- **Mitigation:**
  - Use reliable email service (SendGrid/AWS SES)
  - Retry logic with exponential backoff
  - Email queue with dead-letter handling
- **Contingency:** Manual invitation links, support ticket system

**Risk: Database Migration Issues**
- **Likelihood:** Low
- **Impact:** High
- **Mitigation:**
  - Test migrations on staging
  - Backup before migration
  - Incremental migrations with rollback scripts
- **Contingency:** Rollback procedure, database restoration

### Product Risks

**Risk: Low Feature Adoption**
- **Likelihood:** Medium
- **Impact:** Medium
- **Mitigation:**
  - Clear onboarding guidance
  - In-app tutorials
  - Email follow-ups
- **Contingency:** User research, feature iteration

**Risk: User Confusion with Multiple Paths**
- **Likelihood:** Low
- **Impact:** Low
- **Mitigation:**
  - Clear visual distinctions between paths
  - Contextual help text
  - Video tutorials
- **Contingency:** Simplify UI, add guided tours

---

## Launch Checklist

### Pre-Launch (Week 3, Day 1-2)
- [ ] All unit tests passing (>80% coverage)
- [ ] All integration tests passing
- [ ] E2E tests passing for critical paths
- [ ] Code review completed
- [ ] Security review completed
- [ ] Performance benchmarks met
- [ ] Database migrations tested on staging
- [ ] Email templates reviewed and tested
- [ ] Feature flags configured
- [ ] Monitoring dashboards created
- [ ] Alert rules configured
- [ ] Rollback plan documented
- [ ] Documentation completed

### Launch Day (Week 3, Day 5)
- [ ] Deploy to production
- [ ] Run database migrations
- [ ] Enable feature flags (Phase 1: 10%)
- [ ] Smoke test on production
- [ ] Monitor error rates
- [ ] Check email delivery
- [ ] Verify import jobs processing
- [ ] Test user journeys manually
- [ ] Monitor performance metrics
- [ ] Team on standby for issues

### Post-Launch (Week 3+)
- [ ] Daily metrics review (first week)
- [ ] User feedback collection
- [ ] Bug triage and fixes
- [ ] Gradual rollout (Phase 2-4)
- [ ] Success metrics analysis
- [ ] Lessons learned documentation

---

## Success Criteria

### Launch Success (End of Week 3)
✅ **Must Have:**
- All features deployed to production
- Feature flags working correctly
- No critical bugs
- <2% error rate on new endpoints
- All E2E tests passing

✅ **Should Have:**
- >70% onboarding completion rate
- >50% invitation acceptance rate
- >40% import attempt rate (migration users)

### 1-Month Success
✅ **Growth:**
- >75% onboarding completion rate
- >80% 7-day retention
- >500 users onboarded via new flow

✅ **Engagement:**
- >60% of team-first users send invitations
- >70% of migration users attempt import
- <5 minutes average time to first milestone

✅ **Quality:**
- <1% error rate on all endpoints
- >95% import success rate
- <3s dashboard load time
- >4.0/5.0 user satisfaction score

---

## Post-Launch Enhancements

### v1.1 - Quick Wins (1 month after launch)
- Improved error messages
- Additional CSV validations
- Email template improvements
- Performance optimizations

### v2.0 - Major Enhancements (3 months after launch)
- Advanced import features (update existing records)
- Team collaboration features
- Analytics dashboard
- Custom workflows
- Video tutorials
- Import history and rollback

### v3.0 - Advanced Features (6 months after launch)
- AI-powered data mapping
- Integration with popular PM systems (Yardi, AppFolio)
- Automated import scheduling
- Advanced team permissions
- Multi-tenant import support

---

## Team Communication

### Daily Standups
- Morning sync (15 min)
- Blockers and progress
- Cross-team dependencies

### Weekly Reviews
- Monday: Week planning and task assignment
- Wednesday: Mid-week check-in
- Friday: Demo and retrospective

### Communication Channels
- **Slack #onboarding-v2:** Daily updates, questions
- **GitHub Issues:** Bug tracking, feature requests
- **Jira/Linear:** Sprint planning, task management
- **Confluence:** Documentation, decisions

---

## Key Contacts & Responsibilities

**Product Owner:** [Name]
- Feature prioritization
- User acceptance
- Launch decision

**Tech Lead:** [Name]
- Architecture decisions
- Code review
- Technical risk management

**Backend Lead:** [Name]
- Backend implementation
- API design
- Database schema

**Frontend Lead:** [Name]
- UI/UX implementation
- Component design
- Frontend architecture

**QA Lead:** [Name]
- Test strategy
- Quality gates
- Sign-off

**DevOps Lead:** [Name]
- Deployment pipeline
- Monitoring setup
- Infrastructure scaling

---

## Conclusion

This 3-week implementation plan delivers a comprehensive agency onboarding experience that:

1. **Personalizes** the first-time user experience based on team size and migration status
2. **Empowers** agencies to build teams and delegate work effectively
3. **Accelerates** data migration with bulk CSV import capabilities

**Expected Outcomes:**
- 🚀 50% reduction in time-to-first-property
- 👥 70% increase in team invitation rate
- 📊 90% faster data migration (vs. manual entry)
- ⭐ 80%+ user satisfaction with onboarding

**Next Steps:**
1. Kickoff meeting with full team (Week 0)
2. Finalize resource allocation
3. Begin Week 1 implementation
4. Daily progress tracking and adjustment

---

## Appendix: Quick Reference

### File Structure
```
docs/implementation/agency-onboarding/
├── 01-DASHBOARD_PERSONALIZATION.md
├── 02-TEAM_INVITATION_FLOW.md
├── 03-BULK_IMPORT_SYSTEM.md
└── 04-IMPLEMENTATION_ROADMAP.md (this file)

frontend/maagi-ui/src/
├── components/
│   ├── onboarding/
│   │   └── OnboardingWelcomeBanner.vue
│   ├── team/
│   │   └── TeamInvitationModal.vue
│   └── import/
│       └── BulkImportModal.vue
├── views/
│   └── invitations/
│       └── AcceptInvitationView.vue
├── composables/
│   └── useOnboarding.ts
└── services/
    ├── team.service.ts
    └── import.service.ts

internal/modules/
├── auth/
│   ├── domain/
│   │   ├── onboarding_progress.go
│   │   └── team_invitation.go
│   └── application/services/
│       ├── onboarding_service.go
│       └── team_invitation_service.go
└── import/
    ├── domain/
    │   └── import_job.go
    └── application/services/
        ├── csv_parser.go
        ├── import_validation_service.go
        └── import_execution_service.go
```

### Database Tables
- `user_management.onboarding_progress`
- `user_management.team_invitations`
- `import_management.import_jobs`
- `import_management.validation_results`

### Key API Endpoints
- Onboarding: `/api/v1/users/me/onboarding-progress`
- Invitations: `/api/v1/teams/invitations/bulk`
- Import: `/api/v1/import/validate`, `/api/v1/import/execute`

---

**Document Version:** 1.0
**Last Updated:** 2025-10-11
**Status:** Ready for Implementation
**Approved By:** [Pending]
