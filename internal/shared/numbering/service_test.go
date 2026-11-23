package numbering

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

// trackingRepo records saves/archives for UpdateScheme assertions.
type trackingRepo struct {
	active   *NumberingScheme
	saved    []*NumberingScheme
	archived []domain.ID
	seqSet   map[string]int64
}

func (r *trackingRepo) GetActiveScheme(context.Context, domain.ID, DocumentType) (*NumberingScheme, error) {
	return r.active, nil
}
func (r *trackingRepo) SaveScheme(_ context.Context, s *NumberingScheme) error {
	r.saved = append(r.saved, s)
	r.active = s
	return nil
}
func (r *trackingRepo) ArchiveScheme(_ context.Context, id domain.ID) error {
	r.archived = append(r.archived, id)
	return nil
}
func (r *trackingRepo) ListSchemeHistory(context.Context, domain.ID, DocumentType) ([]*NumberingScheme, error) {
	return r.saved, nil
}
func (r *trackingRepo) SetConfirmed(context.Context, domain.ID, DocumentType, bool) error { return nil }
func (r *trackingRepo) NextSequenceValue(context.Context, domain.ID, DocumentType, string) (int64, error) {
	return 1, nil
}
func (r *trackingRepo) SetSequenceValue(_ context.Context, _ domain.ID, _ DocumentType, scope string, v int64) error {
	if r.seqSet == nil {
		r.seqSet = map[string]int64{}
	}
	r.seqSet[scope] = v
	return nil
}

func TestService_GetActiveScheme_FallsBackToDefault(t *testing.T) {
	svc := NewService(&trackingRepo{active: nil})
	tenantID := domain.NewID()
	sc, err := svc.GetActiveScheme(context.Background(), tenantID, DocumentTypeInvoice)
	require.NoError(t, err)
	require.NotNil(t, sc)
	assert.Equal(t, "INV-{RENTER_CODE}-{YYYY}-{SEQ}", sc.Template)
	assert.Equal(t, tenantID, sc.TenantID)
}

func TestService_PreviewScheme_EntityTokenSampled(t *testing.T) {
	svc := NewService(&trackingRepo{})
	samples, err := svc.PreviewScheme(context.Background(), domain.NewID(), DocumentTypeInvoice, UpdateSchemeInput{
		Template: "INV-{RENTER_CODE}-{YYYY}-{SEQ}", SeqResetMode: ResetYearly, SeqPadding: 4,
	}, 2)
	require.NoError(t, err)
	require.Len(t, samples, 2)
	// Context token gets a sample placeholder, not stripped.
	assert.Contains(t, samples[0], "R-XXXXX")
	assert.NotContains(t, samples[0], "{")
}

func TestService_PreviewScheme(t *testing.T) {
	svc := NewService(&trackingRepo{})
	samples, err := svc.PreviewScheme(context.Background(), domain.NewID(), DocumentTypeInvoice, UpdateSchemeInput{
		Template: "F-{SEQ}", SeqResetMode: ResetYearly, SeqPadding: 4,
	}, 3)
	require.NoError(t, err)
	assert.Equal(t, []string{"F-0001", "F-0002", "F-0003"}, samples)
}

func TestService_PreviewScheme_InvalidTemplate(t *testing.T) {
	svc := NewService(&trackingRepo{})
	_, err := svc.PreviewScheme(context.Background(), domain.NewID(), DocumentTypeInvoice, UpdateSchemeInput{
		Template: "no-uniqueness-token", SeqResetMode: ResetYearly, SeqPadding: 4,
	}, 3)
	require.Error(t, err)
}

func TestService_UpdateScheme_ArchivesAndSaves(t *testing.T) {
	prev := &NumberingScheme{ID: domain.NewID(), DocumentType: DocumentTypeInvoice, Template: "OLD-{SEQ}", SeqResetMode: ResetYearly, SeqPadding: 4}
	repo := &trackingRepo{active: prev}
	svc := NewService(repo)
	tenantID, userID := domain.NewID(), domain.NewID()

	ns, err := svc.UpdateScheme(context.Background(), tenantID, userID, DocumentTypeInvoice, UpdateSchemeInput{
		Template: "NEW-{YYYY}-{SEQ:5}", Prefix: "NEW", SeqResetMode: ResetYearly, SeqPadding: 5, StartingNumber: 100,
	})
	require.NoError(t, err)
	assert.Equal(t, "NEW-{YYYY}-{SEQ:5}", ns.Template)
	assert.False(t, ns.Confirmed, "a new scheme starts unconfirmed")
	assert.Equal(t, []domain.ID{prev.ID}, repo.archived, "old scheme archived")
	require.Len(t, repo.saved, 1)
	require.Len(t, repo.seqSet, 1, "starting number set for exactly one scope")
	for _, v := range repo.seqSet {
		assert.Equal(t, int64(100), v, "starting number applied")
	}
}

func TestService_UpdateScheme_ValidationError(t *testing.T) {
	svc := NewService(&trackingRepo{})
	_, err := svc.UpdateScheme(context.Background(), domain.NewID(), domain.NewID(), DocumentTypeInvoice, UpdateSchemeInput{
		Template: "no-token", SeqResetMode: ResetYearly, SeqPadding: 4,
	})
	require.Error(t, err)
}
