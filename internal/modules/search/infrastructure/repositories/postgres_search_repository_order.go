package repositories

import (
	"fmt"

	"maagi/internal/modules/search/domain"
)

func (r *PostgreSQLSearchRepository) buildOrderClause(query domain.SearchQuery) string {
	orderBy := "created_at"
	if query.SortBy != "" {
		orderBy = query.SortBy
	}
	direction := "DESC"
	if query.SortOrder == domain.SortOrderASC {
		direction = "ASC"
	}
	return fmt.Sprintf("%s %s", orderBy, direction)
}

// limitOffset appends LIMIT/OFFSET placeholders (and their args) when set,
// advancing the placeholder counter. Mirrors applyPagination.
func limitOffset(query domain.SearchQuery, args *[]any, next *int) string {
	clause := ""
	if query.Limit > 0 {
		clause += fmt.Sprintf(" LIMIT $%d", *next)
		*args = append(*args, query.Limit)
		*next++
	}
	if query.Offset > 0 {
		clause += fmt.Sprintf(" OFFSET $%d", *next)
		*args = append(*args, query.Offset)
		*next++
	}
	return clause
}

func (r *PostgreSQLSearchRepository) buildOwnerOrderClause(query domain.SearchQuery) string {
	if query.SortBy == "" {
		return "o.created_at DESC"
	}
	order := "ASC"
	if query.SortOrder == domain.SortOrderDESC {
		order = "DESC"
	}
	switch query.SortBy {
	case "name":
		return fmt.Sprintf("o.first_name %s, o.last_name %s", order, order)
	case "email":
		return fmt.Sprintf("o.email %s", order)
	case "properties_count":
		return fmt.Sprintf("properties_count %s", order)
	case "portfolio_value":
		return fmt.Sprintf("total_portfolio_value %s", order)
	case "monthly_income":
		return fmt.Sprintf("monthly_rental_income %s", order)
	case "created_at", "registered_at":
		return fmt.Sprintf("o.created_at %s", order)
	case "updated_at", "last_active":
		return fmt.Sprintf("o.updated_at %s", order)
	default:
		return "o.created_at DESC"
	}
}

func (r *PostgreSQLSearchRepository) buildRenterOrderClause(query domain.SearchQuery) string {
	if query.SortBy == "" {
		return "u.created_at DESC"
	}
	order := "ASC"
	if query.SortOrder == domain.SortOrderDESC {
		order = "DESC"
	}
	switch query.SortBy {
	case "name":
		return fmt.Sprintf("u.first_name %s, u.last_name %s", order, order)
	case "email":
		return fmt.Sprintf("u.email %s", order)
	case "income":
		return fmt.Sprintf("rp.monthly_income %s", order)
	case "credit_score":
		return fmt.Sprintf("rp.credit_score %s", order)
	case "lease_start":
		return fmt.Sprintf("lease_start_date %s", order)
	case "created_at", "registered_at":
		return fmt.Sprintf("u.created_at %s", order)
	case "updated_at", "last_active":
		return fmt.Sprintf("u.updated_at %s", order)
	default:
		return "u.created_at DESC"
	}
}
