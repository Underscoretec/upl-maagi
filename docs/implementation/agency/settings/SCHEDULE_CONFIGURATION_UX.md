# Schedule Configuration UX & Timezone Strategy

**Date**: 2025-11-22
**Purpose**: Define how agencies configure schedules and handle timezone complexity

---

## Table of Contents

1. [Schedule Configuration UI/UX](#schedule-configuration-uiux)
2. [Timezone Strategy](#timezone-strategy)
3. [Implementation Details](#implementation-details)
4. [User Workflows](#user-workflows)
5. [Edge Cases](#edge-cases)

---

## Schedule Configuration UI/UX

### Overview

Agencies configure automated schedules through the **Agency Configuration Portal** under the "Notifications" section. The UI provides:

1. **Schedule Templates** - Pre-defined schedule types (rent reminders, lease renewals, etc.)
2. **Per-Schedule Configuration** - Timing, channels, recipients, content
3. **Preview & Testing** - See when schedules will trigger, test notifications
4. **Enable/Disable Controls** - Turn schedules on/off without losing configuration

---

### UI Location

```
Agency Portal
└── Configuration
    └── Notifications & Schedules
        ├── 📋 Schedule Templates (List View)
        ├── ⚙️ Configure Schedule (Detail View)
        ├── 📅 Schedule Calendar (Preview)
        └── 🧪 Test Notification
```

**Navigation Path**: `/agency/configuration/notifications/schedules`

---

### Schedule Templates List View

**Component**: `NotificationSchedulesList.vue`

```vue
<template>
  <div class="schedules-list">
    <h2>{{ $t('configuration.schedules.title') }}</h2>
    <p class="subtitle">{{ $t('configuration.schedules.subtitle') }}</p>

    <!-- Filter by category -->
    <div class="schedule-filters">
      <button
        v-for="category in categories"
        :key="category"
        :class="{ active: activeCategory === category }"
        @click="activeCategory = category"
      >
        {{ $t(`configuration.schedules.categories.${category}`) }}
      </button>
    </div>

    <!-- Schedule cards -->
    <div class="schedule-cards">
      <div
        v-for="schedule in filteredSchedules"
        :key="schedule.schedule_type"
        class="schedule-card"
      >
        <!-- Header -->
        <div class="schedule-header">
          <div class="schedule-icon">
            <i :class="getCategoryIcon(schedule.category)"></i>
          </div>
          <div class="schedule-info">
            <h3>{{ $t(`configuration.schedules.types.${schedule.schedule_type}.name`) }}</h3>
            <p>{{ $t(`configuration.schedules.types.${schedule.schedule_type}.description`) }}</p>
          </div>
          <div class="schedule-status">
            <!-- Toggle switch -->
            <label class="switch">
              <input
                type="checkbox"
                :checked="schedule.is_active"
                @change="toggleSchedule(schedule)"
              />
              <span class="slider"></span>
            </label>
          </div>
        </div>

        <!-- Schedule info (if active) -->
        <div v-if="schedule.is_active" class="schedule-details">
          <div class="schedule-timing">
            <i class="icon-clock"></i>
            <span>{{ formatScheduleTiming(schedule) }}</span>
          </div>
          <div class="schedule-channels">
            <i class="icon-channels"></i>
            <span>{{ formatChannels(schedule.config.channels) }}</span>
          </div>
          <div class="schedule-next-run">
            <i class="icon-calendar"></i>
            <span>{{ $t('configuration.schedules.nextRun') }}: {{ formatNextRun(schedule.next_run_at) }}</span>
          </div>
        </div>

        <!-- Actions -->
        <div class="schedule-actions">
          <button @click="configureSchedule(schedule)" class="btn-configure">
            <i class="icon-settings"></i>
            {{ $t('configuration.schedules.configure') }}
          </button>
          <button @click="testSchedule(schedule)" class="btn-test">
            <i class="icon-test"></i>
            {{ $t('configuration.schedules.test') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useScheduleStore } from '@/stores/scheduleStore'

const scheduleStore = useScheduleStore()
const activeCategory = ref('all')

const categories = ['all', 'notification', 'financial', 'reporting']

const filteredSchedules = computed(() => {
  if (activeCategory.value === 'all') {
    return scheduleStore.schedules
  }
  return scheduleStore.schedules.filter(s => s.category === activeCategory.value)
})

const formatScheduleTiming = (schedule) => {
  // Show user-friendly timing: "Daily at 9:00 AM (7, 3, 1 days before)"
  const time = schedule.config.time || '09:00'
  const daysBefore = schedule.config.days_before || []

  if (daysBefore.length > 0) {
    return `Daily at ${time} (${daysBefore.join(', ')} days before due date)`
  }
  return parseCronToHuman(schedule.cron_expression)
}
</script>
```

**Example Schedule Cards:**

```
┌────────────────────────────────────────────────────────┐
│ 🔔 Rent Payment Reminders                       [ ON ] │
│ Send automated reminders before rent due date          │
│                                                         │
│ ⏰ Daily at 9:00 AM (7, 3, 1 days before)              │
│ 📱 Email, SMS, WhatsApp                                │
│ 📅 Next run: Tomorrow at 9:00 AM EST                   │
│                                                         │
│ [⚙️ Configure] [🧪 Test]                               │
└────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────┐
│ 📄 Owner Statement Generation                  [ OFF ] │
│ Generate monthly statements for property owners        │
│                                                         │
│ [⚙️ Configure] [🧪 Test]                               │
└────────────────────────────────────────────────────────┘
```

---

### Schedule Configuration Detail View

**Component**: `ScheduleConfigurationForm.vue`

When user clicks "Configure", show detailed configuration modal/page:

```vue
<template>
  <div class="schedule-config-modal">
    <h2>{{ $t(`configuration.schedules.types.${schedule.schedule_type}.name`) }}</h2>

    <!-- Step 1: Timing Configuration -->
    <section class="config-section">
      <h3>{{ $t('configuration.schedules.config.timing.title') }}</h3>

      <!-- Timing Type Selector -->
      <div class="timing-type">
        <label>{{ $t('configuration.schedules.config.timing.type') }}</label>
        <select v-model="config.timing_type">
          <option value="days_before">{{ $t('configuration.schedules.config.timing.daysBefore') }}</option>
          <option value="specific_time">{{ $t('configuration.schedules.config.timing.specificTime') }}</option>
          <option value="recurring">{{ $t('configuration.schedules.config.timing.recurring') }}</option>
        </select>
      </div>

      <!-- Days Before Configuration (for rent reminders) -->
      <div v-if="config.timing_type === 'days_before'" class="days-before-config">
        <label>{{ $t('configuration.schedules.config.timing.sendReminders') }}</label>
        <div class="days-selector">
          <div v-for="day in [14, 7, 5, 3, 1]" :key="day" class="day-option">
            <input
              type="checkbox"
              :id="`day-${day}`"
              :value="day"
              v-model="config.days_before"
            />
            <label :for="`day-${day}`">{{ day }} {{ $t('common.daysBefore') }}</label>
          </div>
        </div>

        <!-- Custom days -->
        <div class="custom-days">
          <input
            type="number"
            v-model="customDay"
            min="1"
            max="30"
            placeholder="Custom days"
          />
          <button @click="addCustomDay">{{ $t('common.add') }}</button>
        </div>
      </div>

      <!-- Time of Day -->
      <div class="time-config">
        <label>{{ $t('configuration.schedules.config.timing.timeOfDay') }}</label>
        <input type="time" v-model="config.time" />

        <!-- Timezone Display (Agency timezone only for v1) -->
        <div class="timezone-info">
          <i class="icon-timezone"></i>
          <span>{{ $t('configuration.schedules.config.timing.timezone') }}:</span>
          <span class="timezone-display">
            {{ agencyTimezone }}
            <span class="timezone-note">
              ({{ $t('configuration.schedules.config.timing.agencyTimezoneNote') }})
            </span>
          </span>
        </div>

        <!-- Timezone Preview -->
        <div class="timezone-preview">
          <p class="preview-label">{{ $t('configuration.schedules.config.timing.preview') }}:</p>
          <ul>
            <li v-for="example in timezoneExamples" :key="example.tz">
              <strong>{{ example.tz }}</strong>: {{ example.time }}
            </li>
          </ul>
        </div>
      </div>
    </section>

    <!-- Step 2: Channel Configuration -->
    <section class="config-section">
      <h3>{{ $t('configuration.schedules.config.channels.title') }}</h3>

      <div class="channel-selector">
        <div
          v-for="channel in availableChannels"
          :key="channel"
          class="channel-option"
        >
          <input
            type="checkbox"
            :id="`channel-${channel}`"
            :value="channel"
            v-model="config.channels"
          />
          <label :for="`channel-${channel}`">
            <i :class="`icon-${channel}`"></i>
            {{ $t(`configuration.schedules.config.channels.${channel}`) }}
          </label>
        </div>
      </div>
    </section>

    <!-- Step 3: Recipient Configuration -->
    <section class="config-section">
      <h3>{{ $t('configuration.schedules.config.recipients.title') }}</h3>

      <div class="recipient-selector">
        <label>
          <input type="radio" value="all" v-model="config.target_audience" />
          {{ $t('configuration.schedules.config.recipients.allRenters') }}
        </label>
        <label>
          <input type="radio" value="specific" v-model="config.target_audience" />
          {{ $t('configuration.schedules.config.recipients.specificProperties') }}
        </label>
      </div>

      <!-- Property selector (if specific) -->
      <div v-if="config.target_audience === 'specific'" class="property-selector">
        <multiselect
          v-model="config.properties"
          :options="properties"
          :multiple="true"
          track-by="id"
          label="name"
          :placeholder="$t('configuration.schedules.config.recipients.selectProperties')"
        />
      </div>
    </section>

    <!-- Step 4: Template Configuration -->
    <section class="config-section">
      <h3>{{ $t('configuration.schedules.config.template.title') }}</h3>

      <div class="template-selector">
        <select v-model="config.template_id">
          <option
            v-for="template in templates"
            :key="template.id"
            :value="template.id"
          >
            {{ template.name }}
          </option>
        </select>
        <button @click="previewTemplate" class="btn-preview">
          {{ $t('configuration.schedules.config.template.preview') }}
        </button>
      </div>

      <!-- Template variables info -->
      <div class="template-variables">
        <p>{{ $t('configuration.schedules.config.template.availableVariables') }}:</p>
        <ul>
          <li><code>{{ '{tenant_name}' }}</code> - {{ $t('configuration.schedules.variables.tenantName') }}</li>
          <li><code>{{ '{property_address}' }}</code> - {{ $t('configuration.schedules.variables.propertyAddress') }}</li>
          <li><code>{{ '{amount_due}' }}</code> - {{ $t('configuration.schedules.variables.amountDue') }}</li>
          <li><code>{{ '{due_date}' }}</code> - {{ $t('configuration.schedules.variables.dueDate') }}</li>
          <li><code>{{ '{days_until_due}' }}</code> - {{ $t('configuration.schedules.variables.daysUntilDue') }}</li>
        </ul>
      </div>
    </section>

    <!-- Preview Section -->
    <section class="config-section preview-section">
      <h3>{{ $t('configuration.schedules.config.preview.title') }}</h3>

      <div class="schedule-preview">
        <div class="preview-card">
          <h4>{{ $t('configuration.schedules.config.preview.executionTimes') }}</h4>
          <ul>
            <li v-for="exec in upcomingExecutions" :key="exec.date">
              <strong>{{ exec.date }}</strong> at {{ exec.time }}
              <span class="preview-trigger">({{ exec.trigger }})</span>
            </li>
          </ul>
        </div>

        <div class="preview-card">
          <h4>{{ $t('configuration.schedules.config.preview.affectedRenters') }}</h4>
          <p>{{ affectedRentersCount }} {{ $t('configuration.schedules.config.preview.rentersWillReceive') }}</p>
        </div>
      </div>
    </section>

    <!-- Actions -->
    <div class="modal-actions">
      <button @click="cancelConfig" class="btn-cancel">
        {{ $t('common.cancel') }}
      </button>
      <button @click="testConfig" class="btn-test">
        {{ $t('configuration.schedules.config.actions.testNow') }}
      </button>
      <button @click="saveConfig" class="btn-save">
        {{ $t('common.save') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { DateTime } from 'luxon'

const config = ref({
  timing_type: 'days_before',
  days_before: [7, 3, 1],
  time: '09:00',
  channels: ['email', 'sms'],
  target_audience: 'all',
  properties: [],
  template_id: null
})

// Agency timezone loaded from tenant_settings
const agencyTimezone = ref(userStore.agencyTimezone || 'America/New_York')

const timezoneExamples = computed(() => {
  const baseTime = config.value.time

  // Show what this time means in different timezones (for reference)
  const dt = DateTime.fromFormat(baseTime, 'HH:mm', { zone: agencyTimezone.value })

  return [
    {
      tz: `Agency Time (${agencyTimezone.value})`,
      time: dt.toFormat('h:mm a')
    },
    {
      tz: 'New York (EST)',
      time: dt.setZone('America/New_York').toFormat('h:mm a')
    },
    {
      tz: 'London (GMT)',
      time: dt.setZone('Europe/London').toFormat('h:mm a')
    },
    {
      tz: 'Lagos (WAT)',
      time: dt.setZone('Africa/Lagos').toFormat('h:mm a')
    }
  ]
})

const upcomingExecutions = computed(() => {
  // Calculate next 5 execution times based on config
  // This shows users when their schedule will actually run
  return calculateUpcomingExecutions(config.value)
})
</script>
```

---

## Timezone Strategy

### Problem Statement

Timezone handling is complex due to multiple stakeholders:

1. **Agency Timezone** - Where the agency is located
2. **Tenant Timezone** - Where the renter/property is located
3. **User Timezone** - Where the property manager is viewing the schedule
4. **Execution Timezone** - When should the schedule actually trigger?

### Approach: Agency Timezone Only (v1)

**Decision**: For initial implementation, we use **agency timezone only** (stored in `tenant.tenant_settings`).

Future enhancements can add per-renter/owner timezone preferences if needed.

---

### Agency Timezone Strategy ✅

**How it works**:
- Agency timezone is stored in `tenant.tenant_settings` with key `agency_timezone`
- All schedules use this timezone
- All renters/owners receive notifications at the same time (agency business hours)
- Simple, predictable, one execution time

**Example**:
- Agency in New York (EST) - stored in `tenant_settings.agency_timezone = "America/New_York"`
- Schedule: "Send rent reminders at 9 AM"
- **Result**: All renters/owners receive notification at 9 AM EST (regardless of their location)

**Database**:
```sql
-- Store agency timezone in tenant_settings
INSERT INTO tenant.tenant_settings (tenant_id, setting_key, setting_value) VALUES (
    '<tenant-id>',
    'agency_timezone',
    '"America/New_York"'::jsonb
);

-- Create schedule using agency timezone
INSERT INTO messaging.tenant_schedules (tenant_id, schedule_definition_id, timezone, config) VALUES (
    '<tenant-id>',
    '<schedule-definition-id>',
    'America/New_York',  -- From tenant_settings.agency_timezone
    '{"time": "09:00", "days_before": [7, 3, 1]}'::jsonb
);
```

**Pros**:
- ✅ Simple - one execution time
- ✅ Predictable for agency staff
- ✅ Easy to reason about and debug
- ✅ No additional database columns needed

**When this works well**:
- Domestic agencies (all users in same country/timezone)
- Agencies with defined business hours
- Small timezone differences are acceptable

---

### Future Enhancement: Per-User Timezone Preferences

**Note**: This can be added later without schema changes to existing tables.

**Approach**:
```sql
-- Future: Add timezone preference columns if needed
ALTER TABLE owner.owners
ADD COLUMN preferred_timezone VARCHAR(50);

ALTER TABLE renter.renters  -- Assuming this will be the table name
ADD COLUMN preferred_timezone VARCHAR(50);

-- Schedules would then check:
-- COALESCE(user.preferred_timezone, agency.timezone, 'UTC')
```

**Not needed for v1** - agency timezone is sufficient for initial release

---

### Implementation Details

#### 1. Cron Expression Generation

**Agency Timezone Strategy** (v1 - Simple):
```go
func GenerateCronExpression(schedule *TenantSchedule) string {
    time := schedule.Config["time"].(string)  // "09:00"
    timezone := schedule.Timezone              // From tenant_settings.agency_timezone

    // Parse time
    hour, minute := parseTime(time)

    // Generate cron: "0 9 * * *" (every day at 9 AM)
    return fmt.Sprintf("0 %d %d * * *", minute, hour)
}

// Helper: Load agency timezone from tenant_settings
func GetAgencyTimezone(ctx context.Context, tenantID domain.ID) (string, error) {
    setting, err := tenantSettingsRepo.GetByKey(ctx, tenantID, "agency_timezone")
    if err != nil {
        return "UTC", err  // Fallback to UTC
    }

    var timezone string
    json.Unmarshal(setting.Value, &timezone)
    return timezone, nil
}
```

#### 2. Universal Scheduler Timezone Handling

```go
func (s *UniversalScheduler) registerSchedule(schedule *TenantSchedule) error {
    // v1: Simple agency timezone only
    cronExpr := GenerateCronExpression(schedule)
    location, err := time.LoadLocation(schedule.Timezone)
    if err != nil {
        // Fallback to UTC if timezone invalid
        location = time.UTC
        s.logger.Warn("Invalid timezone, using UTC",
            domain.Field{Key: "timezone", Value: schedule.Timezone},
            domain.Field{Key: "schedule_id", Value: schedule.ID})
    }

    // Create cron with agency timezone
    cronWithTZ := cron.New(cron.WithLocation(location))
    entryID, err := cronWithTZ.AddFunc(cronExpr, func() {
        s.executeSchedule(context.Background(), schedule)
    })

    if err != nil {
        return fmt.Errorf("failed to add cron job: %w", err)
    }

    cronWithTZ.Start()

    // Store entry ID for later removal
    s.mu.Lock()
    s.jobs[schedule.ID.String()] = entryID
    s.mu.Unlock()

    s.logger.Info("Schedule registered",
        domain.Field{Key: "schedule_id", Value: schedule.ID},
        domain.Field{Key: "cron", Value: cronExpr},
        domain.Field{Key: "timezone", Value: schedule.Timezone})

    return nil
}
```

#### 3. Frontend Timezone Display

```typescript
// composables/useTimezoneDisplay.ts
import { DateTime } from 'luxon'

export function useTimezoneDisplay() {
  const { userTimezone, agencyTimezone } = useUserContext()

  /**
   * Convert schedule time to user's local timezone for display
   */
  const displayScheduleTime = (
    scheduleTime: string,
    scheduleTimezone: string
  ): string => {
    const dt = DateTime.fromFormat(scheduleTime, 'HH:mm', {
      zone: scheduleTimezone
    })

    // Convert to user's timezone for display
    const userDt = dt.setZone(userTimezone.value)

    return userDt.toFormat('h:mm a ZZZZ')  // "9:00 AM EST"
  }

  /**
   * Show next execution time in user's timezone
   */
  const displayNextRun = (nextRunAt: Date, scheduleTimezone: string): string => {
    const dt = DateTime.fromJSDate(nextRunAt, { zone: scheduleTimezone })
    const userDt = dt.setZone(userTimezone.value)

    return userDt.toRelative() + ' (' + userDt.toFormat('LLL dd, h:mm a ZZZZ') + ')'
    // "in 2 hours (Nov 22, 9:00 AM EST)"
  }

  /**
   * Calculate upcoming executions for preview
   */
  const calculateUpcomingExecutions = (config: ScheduleConfig) => {
    const { time, days_before, timezone } = config
    const now = DateTime.now().setZone(timezone)

    const executions = []
    const today = now.startOf('day')

    // For "days before" schedules
    for (let i = 0; i < 5; i++) {
      const futureDate = today.plus({ days: i })
      const execTime = futureDate.set({
        hour: parseInt(time.split(':')[0]),
        minute: parseInt(time.split(':')[1])
      })

      if (execTime > now) {
        executions.push({
          date: execTime.toFormat('LLL dd, yyyy'),
          time: execTime.toFormat('h:mm a ZZZZ'),
          trigger: `${days_before[0]} days before rent due`
        })
      }
    }

    return executions
  }

  return {
    displayScheduleTime,
    displayNextRun,
    calculateUpcomingExecutions
  }
}
```

---

### User Workflows

#### Workflow 1: Configure Rent Reminder Schedule

```
1. Agency Manager navigates to Configuration > Notifications & Schedules
2. Finds "Rent Payment Reminders" card
3. Clicks "Configure"
4. Modal opens with configuration form:

   ┌─────────────────────────────────────────────────────┐
   │ Configure: Rent Payment Reminders                   │
   ├─────────────────────────────────────────────────────┤
   │                                                      │
   │ ⏰ Timing                                            │
   │ ☑ 7 days before  ☑ 3 days before  ☑ 1 day before  │
   │ Custom: [__] days before [Add]                      │
   │                                                      │
   │ Time: [09:00] ⏰                                     │
   │                                                      │
   │ Timezone: ● Agency timezone (EST)                   │
   │           ○ Tenant local time                       │
   │           ○ Custom timezone                         │
   │                                                      │
   │ Preview:                                            │
   │ • New York (EST): 9:00 AM                          │
   │ • London (GMT): 2:00 PM                            │
   │ • Lagos (WAT): 3:00 PM                             │
   │                                                      │
   │ 📱 Channels                                         │
   │ ☑ Email  ☑ SMS  ☐ WhatsApp                        │
   │                                                      │
   │ 👥 Recipients                                       │
   │ ● All renters                                       │
   │ ○ Specific properties                              │
   │                                                      │
   │ 📄 Template                                         │
   │ [Standard Rent Reminder ▼] [Preview]              │
   │                                                      │
   │ 📅 Preview Upcoming Executions                      │
   │ • Nov 23, 2025 at 9:00 AM EST (7 days before)     │
   │ • Nov 27, 2025 at 9:00 AM EST (3 days before)     │
   │ • Nov 29, 2025 at 9:00 AM EST (1 day before)      │
   │                                                      │
   │ Affected renters: 247 renters will receive         │
   │                                                      │
   │ [Cancel] [Test Now] [Save]                         │
   └─────────────────────────────────────────────────────┘

5. User selects options
6. Clicks "Save"
7. Schedule is created in database
8. Universal scheduler loads schedule
9. Cron jobs registered
10. User sees confirmation toast: "Rent reminder schedule saved successfully"
```

#### Workflow 2: Test Schedule

```
1. User clicks "Test Now" button
2. Modal appears:

   ┌──────────────────────────────────────────┐
   │ Test Rent Reminder Schedule              │
   ├──────────────────────────────────────────┤
   │                                           │
   │ Send test notification to:                │
   │ ● Myself (manager@agency.com)            │
   │ ○ Specific tenant                        │
   │   [Select tenant ▼]                      │
   │                                           │
   │ Channels:                                 │
   │ ☑ Email  ☐ SMS  ☐ WhatsApp              │
   │                                           │
   │ [Cancel] [Send Test]                     │
   └──────────────────────────────────────────┘

3. User selects options
4. Clicks "Send Test"
5. Backend creates test event and sends notification
6. User receives test notification
7. Confirmation: "Test notification sent successfully"
```

#### Workflow 3: View Schedule Calendar

```
Agency Manager can view all scheduled executions in calendar view:

┌─────────────────────────────────────────────────────┐
│ Schedule Calendar                    [Week ▼] [>]   │
├─────────────────────────────────────────────────────┤
│                                                      │
│ Monday, Nov 22        Tuesday, Nov 23               │
│ 9:00 AM  🔔 Rent Reminder (247 tenants)            │
│ 6:00 PM  📊 Daily Report                           │
│                        9:00 AM  🔔 Rent Reminder    │
│                                                      │
│ Wednesday, Nov 24     Thursday, Nov 25              │
│ 9:00 AM  🔔 Tax Reminder (15 owners)               │
│                        6:00 AM  💰 Owner Statements │
│                                                      │
└─────────────────────────────────────────────────────┘
```

---

### Edge Cases & Solutions

#### Edge Case 1: Daylight Saving Time

**Problem**: Schedules configured for "9 AM EST" - what happens during DST transitions?

**Solution**: Use `America/New_York` (not "EST") - timezone database handles DST automatically

```go
location, _ := time.LoadLocation("America/New_York")
// Automatically adjusts for EST (winter) and EDT (summer)
```

#### Edge Case 2: User in Different Timezone Viewing Schedule

**Problem**: Manager in London viewing schedule configured in New York time

**Solution**: Always display in user's timezone with context

```typescript
// Display: "Next run: Tomorrow at 2:00 PM GMT (9:00 AM EST)"
const displayText = `${userLocalTime} (${scheduleTime} ${scheduleTimezone})`
```

#### Edge Case 3: User Relocates to Different Timezone

**Current Behavior (v1)**: User still receives notifications at agency time

**Future Enhancement**: Add user preference
```sql
-- Can be added later if needed
ALTER TABLE renter.renters ADD COLUMN preferred_timezone VARCHAR(50);
ALTER TABLE owner.owners ADD COLUMN preferred_timezone VARCHAR(50);
```

#### Edge Case 4: Schedule Configured for "7 days before" but Payment Already Past Due

**Problem**: Schedule triggers but payment due date was 10 days ago

**Solution**: Skip execution if business logic doesn't make sense

```go
func (h *RentReminderHandler) shouldExecute(tenantID domain.ID) bool {
    lease := h.leaseRepo.GetActiveLease(tenantID)

    // Don't send if past due
    if lease.NextPaymentDue.Before(time.Now()) {
        return false
    }

    // Don't send if too far in future
    if lease.NextPaymentDue.After(time.Now().Add(30 * 24 * time.Hour)) {
        return false
    }

    return true
}
```

---

## Summary

### How Agencies Schedule Events (v1)

1. **Via Configuration Portal UI** (`/agency/configuration/notifications/schedules`)
2. **Pre-defined Templates** (rent reminders, lease renewals, owner statements, etc.)
3. **Rich Configuration Options**:
   - Timing (days before, specific time, recurring)
   - Channels (email, SMS, WhatsApp)
   - Recipients (all renters/owners, specific properties)
   - Templates (customizable message content)
   - Time of day (with timezone preview)

### Timezone Strategy (v1 - Simplified)

**Single Approach**: **Agency Timezone Only**

**How it works**:
- Agency timezone stored in `tenant.tenant_settings` (key: `agency_timezone`)
- All schedules execute in agency timezone
- All renters/owners receive notifications at same time
- Simple, predictable, one execution time

**Implementation**:
- Load agency timezone from `tenant_settings.agency_timezone`
- Create cron jobs with agency timezone
- Use `Luxon` for timezone conversions in UI
- Display times in user's local timezone with agency time context
- Use IANA timezone database (`America/New_York`, not "EST")
- Handle DST automatically via timezone database

**Database** (No new columns needed!):
```sql
-- Store agency timezone in existing tenant_settings table
INSERT INTO tenant.tenant_settings (tenant_id, setting_key, setting_value) VALUES (
    '<tenant-id>',
    'agency_timezone',
    '"America/New_York"'::jsonb
);

-- Schedules reference this timezone
CREATE TABLE messaging.tenant_schedules (
    timezone VARCHAR(100) DEFAULT 'UTC',  -- Populated from agency_timezone
    config JSONB NOT NULL
);
```

**Future Enhancements** (not in v1):
- Per-renter/owner timezone preferences (add column when needed)
- Multiple timezone support (tenant local time strategy)
- Custom timezone override per schedule

**Next Steps**:
1. Implement UI components with agency timezone display
2. Add timezone conversion utilities
3. Implement scheduler backend with agency timezone support
