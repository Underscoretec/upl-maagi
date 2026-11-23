package repositories

import (
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/shared/domain/scheduling"
	schedulingdb "maagi/internal/shared/infrastructure/sqlc/scheduling/gen"
)

// tenant_schedule_mappers.go — row↔domain + param mappers for the sqlc migration
// of PostgresTenantScheduleRepository. The read direction is the inverse of the
// write direction; both cover all 40 columns of messaging.tenant_schedules.

func tenantScheduleRowToDomain(row schedulingdb.MessagingTenantSchedule) *scheduling.TenantSchedule {
	return &scheduling.TenantSchedule{
		ID:                    pgUUIDToID(row.ID),
		TenantID:              pgUUIDToID(row.TenantID),
		ScheduleDefinitionID:  pgUUIDToID(row.ScheduleDefinitionID),
		Name:                  row.Name,
		Description:           pgTextValue(row.Description),
		Timezone:              row.Timezone,
		CronExpression:        row.CronExpression,
		OccurrenceType:        scheduling.OccurrenceType(row.OccurrenceType),
		Config:                json.RawMessage(row.Config),
		CalendarEventType:     pgTextValue(row.CalendarEventType),
		EventTitle:            pgTextValue(row.EventTitle),
		EventDescription:      pgTextValue(row.EventDescription),
		EventLocation:         pgTextValue(row.EventLocation),
		EventStartTime:        timePtrFromPg(row.EventStartTime),
		EventEndTime:          timePtrFromPg(row.EventEndTime),
		EventAttendees:        json.RawMessage(row.EventAttendees),
		EventReminderMinutes:  pgInt4Value(row.EventReminderMinutes),
		IsAllDay:              pgBoolValue(row.IsAllDay),
		IsCalendarEvent:       pgBoolValue(row.IsCalendarEvent),
		CalendarEventMetadata: json.RawMessage(row.CalendarEventMetadata),
		IsActive:              row.IsActive,
		Status:                scheduling.ScheduleStatus(row.Status),
		NextRunAt:             timePtrFromPg(row.NextRunAt),
		LastRunAt:             timePtrFromPg(row.LastRunAt),
		TotalRuns:             int(row.TotalRuns),
		SuccessfulRuns:        int(row.SuccessfulRuns),
		FailedRuns:            int(row.FailedRuns),
		LastError:             pgTextValue(row.LastError),
		ConsecutiveFailures:   int(row.ConsecutiveFailures),
		MaxRuns:               pgInt4ToIntPtr(row.MaxRuns),
		StartDate:             timePtrFromPgDate(row.StartDate),
		EndDate:               timePtrFromPgDate(row.EndDate),
		Tags:                  json.RawMessage(row.Tags),
		Metadata:              json.RawMessage(row.Metadata),
		CreatedAt:             timestampFromPg(row.CreatedAt),
		UpdatedAt:             timestampFromPg(row.UpdatedAt),
		DeletedAt:             timestampPtrFromPg(row.DeletedAt),
		CreatedBy:             pgUUIDToID(row.CreatedBy),
		UpdatedBy:             pgUUIDToIDPtr(row.UpdatedBy),
		Version:               int(row.Version),
	}
}

func tenantScheduleRowsToDomain(rows []schedulingdb.MessagingTenantSchedule) []*scheduling.TenantSchedule {
	out := make([]*scheduling.TenantSchedule, 0, len(rows))
	for i := range rows {
		out = append(out, tenantScheduleRowToDomain(rows[i]))
	}
	return out
}

func tenantScheduleToCreateParams(s *scheduling.TenantSchedule) schedulingdb.CreateTenantScheduleParams {
	return schedulingdb.CreateTenantScheduleParams{
		ID:                    idToPgUUID(s.ID),
		TenantID:              idToPgUUID(s.TenantID),
		ScheduleDefinitionID:  idToPgUUID(s.ScheduleDefinitionID),
		Name:                  s.Name,
		Description:           pgText(s.Description),
		Timezone:              s.Timezone,
		CronExpression:        s.CronExpression,
		OccurrenceType:        string(s.OccurrenceType),
		Config:                []byte(s.Config),
		CalendarEventType:     pgText(s.CalendarEventType),
		EventTitle:            pgText(s.EventTitle),
		EventDescription:      pgText(s.EventDescription),
		EventLocation:         pgText(s.EventLocation),
		EventStartTime:        pgTimestamptzFromTimePtr(s.EventStartTime),
		EventEndTime:          pgTimestamptzFromTimePtr(s.EventEndTime),
		EventAttendees:        []byte(s.EventAttendees),
		EventReminderMinutes:  pgInt4(s.EventReminderMinutes),
		IsAllDay:              pgBool(s.IsAllDay),
		IsCalendarEvent:       pgBool(s.IsCalendarEvent),
		CalendarEventMetadata: []byte(s.CalendarEventMetadata),
		IsActive:              s.IsActive,
		Status:                string(s.Status),
		NextRunAt:             pgTimestamptzFromTimePtr(s.NextRunAt),
		LastRunAt:             pgTimestamptzFromTimePtr(s.LastRunAt),
		TotalRuns:             int32(s.TotalRuns),
		SuccessfulRuns:        int32(s.SuccessfulRuns),
		FailedRuns:            int32(s.FailedRuns),
		LastError:             pgText(s.LastError),
		ConsecutiveFailures:   int32(s.ConsecutiveFailures),
		MaxRuns:               pgInt4FromIntPtr(s.MaxRuns),
		StartDate:             pgDateFromTimePtr(s.StartDate),
		EndDate:               pgDateFromTimePtr(s.EndDate),
		Tags:                  []byte(s.Tags),
		Metadata:              []byte(s.Metadata),
		CreatedAt:             pgTimestamptzFromTime(s.CreatedAt.Time()),
		UpdatedAt:             pgTimestamptzFromTime(s.UpdatedAt.Time()),
		DeletedAt:             pgTimestamptzFromTimestampPtr(s.DeletedAt),
		CreatedBy:             idToPgUUID(s.CreatedBy),
		UpdatedBy:             idPtrToPgUUID(s.UpdatedBy),
		Version:               int32(s.Version),
	}
}

func tenantScheduleToUpdateParams(s *scheduling.TenantSchedule) schedulingdb.UpdateTenantScheduleParams {
	return schedulingdb.UpdateTenantScheduleParams{
		ScheduleDefinitionID:  idToPgUUID(s.ScheduleDefinitionID),
		Name:                  s.Name,
		Description:           pgText(s.Description),
		Timezone:              s.Timezone,
		CronExpression:        s.CronExpression,
		OccurrenceType:        string(s.OccurrenceType),
		Config:                []byte(s.Config),
		CalendarEventType:     pgText(s.CalendarEventType),
		EventTitle:            pgText(s.EventTitle),
		EventDescription:      pgText(s.EventDescription),
		EventLocation:         pgText(s.EventLocation),
		EventStartTime:        pgTimestamptzFromTimePtr(s.EventStartTime),
		EventEndTime:          pgTimestamptzFromTimePtr(s.EventEndTime),
		EventAttendees:        []byte(s.EventAttendees),
		EventReminderMinutes:  pgInt4(s.EventReminderMinutes),
		IsAllDay:              pgBool(s.IsAllDay),
		IsCalendarEvent:       pgBool(s.IsCalendarEvent),
		CalendarEventMetadata: []byte(s.CalendarEventMetadata),
		IsActive:              s.IsActive,
		Status:                string(s.Status),
		NextRunAt:             pgTimestamptzFromTimePtr(s.NextRunAt),
		LastRunAt:             pgTimestamptzFromTimePtr(s.LastRunAt),
		TotalRuns:             int32(s.TotalRuns),
		SuccessfulRuns:        int32(s.SuccessfulRuns),
		FailedRuns:            int32(s.FailedRuns),
		LastError:             pgText(s.LastError),
		ConsecutiveFailures:   int32(s.ConsecutiveFailures),
		MaxRuns:               pgInt4FromIntPtr(s.MaxRuns),
		StartDate:             pgDateFromTimePtr(s.StartDate),
		EndDate:               pgDateFromTimePtr(s.EndDate),
		Tags:                  []byte(s.Tags),
		Metadata:              []byte(s.Metadata),
		UpdatedAt:             pgTimestamptzFromTime(s.UpdatedAt.Time()),
		DeletedAt:             pgTimestamptzFromTimestampPtr(s.DeletedAt),
		UpdatedBy:             idPtrToPgUUID(s.UpdatedBy),
		Version:               int32(s.Version),
		ID:                    idToPgUUID(s.ID),
	}
}

func tenantScheduleToOptimisticParams(s *scheduling.TenantSchedule, currentVersion int) schedulingdb.UpdateTenantScheduleOptimisticParams {
	return schedulingdb.UpdateTenantScheduleOptimisticParams{
		ScheduleDefinitionID:  idToPgUUID(s.ScheduleDefinitionID),
		Name:                  s.Name,
		Description:           pgText(s.Description),
		Timezone:              s.Timezone,
		CronExpression:        s.CronExpression,
		OccurrenceType:        string(s.OccurrenceType),
		Config:                []byte(s.Config),
		CalendarEventType:     pgText(s.CalendarEventType),
		EventTitle:            pgText(s.EventTitle),
		EventDescription:      pgText(s.EventDescription),
		EventLocation:         pgText(s.EventLocation),
		EventStartTime:        pgTimestamptzFromTimePtr(s.EventStartTime),
		EventEndTime:          pgTimestamptzFromTimePtr(s.EventEndTime),
		EventAttendees:        []byte(s.EventAttendees),
		EventReminderMinutes:  pgInt4(s.EventReminderMinutes),
		IsAllDay:              pgBool(s.IsAllDay),
		IsCalendarEvent:       pgBool(s.IsCalendarEvent),
		CalendarEventMetadata: []byte(s.CalendarEventMetadata),
		IsActive:              s.IsActive,
		Status:                string(s.Status),
		NextRunAt:             pgTimestamptzFromTimePtr(s.NextRunAt),
		LastRunAt:             pgTimestamptzFromTimePtr(s.LastRunAt),
		TotalRuns:             int32(s.TotalRuns),
		SuccessfulRuns:        int32(s.SuccessfulRuns),
		FailedRuns:            int32(s.FailedRuns),
		LastError:             pgText(s.LastError),
		ConsecutiveFailures:   int32(s.ConsecutiveFailures),
		MaxRuns:               pgInt4FromIntPtr(s.MaxRuns),
		StartDate:             pgDateFromTimePtr(s.StartDate),
		EndDate:               pgDateFromTimePtr(s.EndDate),
		Tags:                  []byte(s.Tags),
		Metadata:              []byte(s.Metadata),
		UpdatedAt:             pgTimestamptzFromTime(s.UpdatedAt.Time()),
		DeletedAt:             pgTimestamptzFromTimestampPtr(s.DeletedAt),
		UpdatedBy:             idPtrToPgUUID(s.UpdatedBy),
		NewVersion:            int32(s.Version),
		ID:                    idToPgUUID(s.ID),
		CurrentVersion:        int32(currentVersion),
	}
}

// pgtypeBoolPtr maps an optional bool to a pgtype.Bool (nil ⇒ NULL, for the
// ListRecurringSchedules narg is_active filter).
func pgtypeBoolPtr(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}
