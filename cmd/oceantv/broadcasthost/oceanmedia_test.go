/*
AUTHORS
  Elliot Shine <elliot@ausocean.org>

LICENSE
  Copyright (C) 2026 the Australian Ocean Lab (AusOcean)

  This file is part of Ocean TV. Ocean TV is free software: you can
  redistribute it and/or modify it under the terms of the GNU
  General Public License as published by the Free Software
  Foundation, either version 3 of the License, or (at your option)
  any later version.

  Ocean TV is distributed in the hope that it will be useful,
  but WITHOUT ANY WARRANTY; without even the implied warranty of
  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
  GNU General Public License for more details.

  You should have received a copy of the GNU General Public License
  in gpl.txt. If not, see <http://www.gnu.org/licenses/>.
*/

package broadcasthost

import (
	"context"
	"testing"
	"time"

	"github.com/ausocean/cloud/datastore"
	"github.com/ausocean/cloud/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOceanMediaBroadcastHealth(t *testing.T) {
	model.RegisterEntities()
	ctx := context.Background()
	store, err := datastore.NewStore(ctx, "file", "", t.TempDir())
	require.NoError(t, err)

	now := time.Now()
	om := &OceanMedia{
		store: store,
		now:   func() time.Time { return now },
	}

	t.Run("EmptySID", func(t *testing.T) {
		_, err := om.BroadcastHealth(ctx, "")
		assert.Error(t, err)
	})

	t.Run("NoSegmentsBeforeStart", func(t *testing.T) {
		bc, err := model.CreateBroadcastEvent(ctx, store, model.BroadcastEvent{
			ConfigID: "cfg-not-started",
		})
		require.NoError(t, err)

		issue, err := om.BroadcastHealth(ctx, bc.ID)
		assert.NoError(t, err)
		assert.Empty(t, issue)
	})

	t.Run("NoSegmentsWithinStartupGrace", func(t *testing.T) {
		bc, err := model.CreateBroadcastEvent(ctx, store, model.BroadcastEvent{
			ConfigID: "cfg-grace",
		})
		require.NoError(t, err)
		require.NoError(t, model.SetBroadcastEventStart(ctx, store, bc.ID))

		om.now = func() time.Time { return time.Now().Add(healthNoDataThreshold / 2) }
		issue, err := om.BroadcastHealth(ctx, bc.ID)
		assert.NoError(t, err)
		assert.Empty(t, issue)
	})

	t.Run("NoSegmentsPastStartupGrace", func(t *testing.T) {
		bc, err := model.CreateBroadcastEvent(ctx, store, model.BroadcastEvent{
			ConfigID: "cfg-no-segments-stale",
		})
		require.NoError(t, err)
		require.NoError(t, model.SetBroadcastEventStart(ctx, store, bc.ID))

		om.now = func() time.Time { return time.Now().Add(healthNoDataThreshold + time.Second) }
		issue, err := om.BroadcastHealth(ctx, bc.ID)
		assert.NoError(t, err)
		assert.Equal(t, "noData", issue)
	})

	t.Run("RecentSegmentHealthy", func(t *testing.T) {
		bc, err := model.CreateBroadcastEvent(ctx, store, model.BroadcastEvent{
			ConfigID: "cfg-healthy",
		})
		require.NoError(t, err)

		seg, err := model.CreateMtsMediaV2(ctx, store, model.MtsMediaV2{
			MID:         1,
			ClipID:      "clip-recent",
			BroadcastID: bc.ID,
		})
		require.NoError(t, err)

		om.now = func() time.Time { return seg.Date.Add(healthNoDataThreshold / 2) }
		issue, err := om.BroadcastHealth(ctx, bc.ID)
		assert.NoError(t, err)
		assert.Empty(t, issue)
	})

	t.Run("StaleSegmentReturnsNoData", func(t *testing.T) {
		bc, err := model.CreateBroadcastEvent(ctx, store, model.BroadcastEvent{
			ConfigID: "cfg-stale",
		})
		require.NoError(t, err)

		seg, err := model.CreateMtsMediaV2(ctx, store, model.MtsMediaV2{
			MID:         1,
			ClipID:      "clip-stale",
			BroadcastID: bc.ID,
		})
		require.NoError(t, err)

		om.now = func() time.Time { return seg.Date.Add(healthNoDataThreshold + time.Second) }
		issue, err := om.BroadcastHealth(ctx, bc.ID)
		assert.NoError(t, err)
		assert.Equal(t, "noData", issue)
	})
}
