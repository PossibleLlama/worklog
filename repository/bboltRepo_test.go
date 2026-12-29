package repository

import (
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/PossibleLlama/worklog/model"
	"github.com/stretchr/testify/require"
)

func TestBBoltEditRetainsRevisionsFromAnExistingDatabase(t *testing.T) {
	originalPath := filePath
	t.Cleanup(func() { filePath = originalPath })
	repo := NewBBoltRepo(filepath.Join(t.TempDir(), "worklog.db"))
	when := time.Date(2023, time.January, 24, 15, 0, 0, 0, time.UTC)
	original := model.Work{
		ID:             "example-id",
		Revision:       3,
		Title:          "Previous work",
		When:           when,
		WhenQueryEpoch: when.Unix(),
		CreatedAt:      when,
	}

	// Populate the existing snapshot bucket as a pre-upgrade installation would.
	db, err := openReadWrite()
	require.NoError(t, err)
	saveErr := db.Save(&original)
	require.NoError(t, db.Close())
	require.NoError(t, saveErr)

	update := original
	update.Update(model.Work{Title: "Edited work"})
	require.NoError(t, repo.Save(&update))

	all, err := repo.GetAll()
	require.NoError(t, err)
	require.Len(t, all, 2)
	sort.Slice(all, func(i, j int) bool { return all[i].Revision < all[j].Revision })
	require.Equal(t, []int{3, 4}, []int{all[0].Revision, all[1].Revision})
	require.Equal(t, []string{"Previous work", "Edited work"}, []string{all[0].Title, all[1].Title})

	current, err := repo.GetByID("example", &model.Work{})
	require.NoError(t, err)
	require.Equal(t, "Edited work", current.Title)
	between, err := repo.GetAllBetweenDates(when.Add(-time.Hour), when.Add(time.Hour), &model.Work{})
	require.NoError(t, err)
	require.Len(t, between, 1)
	require.Equal(t, 4, between[0].Revision)

	broken := update
	broken.Revision++
	broken.CreatedAt = time.Date(10000, time.January, 1, 0, 0, 0, 0, time.UTC)
	require.Error(t, repo.Save(&broken))

	all, err = repo.GetAll()
	require.NoError(t, err)
	require.Len(t, all, 2, "a failed save must not commit the archive entry")

	conflicting := update
	conflicting.Title = "Conflicting edit"
	require.Error(t, repo.Save(&conflicting))
	current, err = repo.GetByID(original.ID, &model.Work{})
	require.NoError(t, err)
	require.Equal(t, "Edited work", current.Title)
}
