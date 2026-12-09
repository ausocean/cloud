/*
DESCRIPTION
  MtsMediaV2 datastore type and functions.

AUTHORS
  Elliot Shine <elliot@ausocean.org>

LICENSE
  Copyright (C) 2019-2026 the Australian Ocean Lab (AusOcean).

  This is free software: you can redistribute it and/or modify it
  under the terms of the GNU General Public License as published by
  the Free Software Foundation, either version 3 of the License, or
  (at your option) any later version.

  This is distributed in the hope that it will be useful, but WITHOUT
  ANY WARRANTY; without even the implied warranty of MERCHANTABILITY
  or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU General Public
  License for more details.

  You should have received a copy of the GNU General Public License in
  gpl.txt. If not, see http://www.gnu.org/licenses/.
*/

package model

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ausocean/cloud/datastore"
)

const (
	typeMtsMediaV2 = "MtsMediaV2" // MtsMediaV2 datastore type.
)

// maxMtsMediaV2 is the default maximum number of MtsMediaV2 entities
// returned for a broadcast when no limit is supplied. It is sized to
// accommodate a full day of OceanMedia segments (an 8 hour broadcast at
// roughly 2.5 second segments is around 12,000 segments).
const maxMtsMediaV2 = 20000

type MtsMediaV2 struct {
	MID           int64     `json:"mid"`           // Media ID.
	ClipID        string    `json:"clipID"`        // Unique clip identifier (e.g. a UUID), used as the entity key.
	Geohash       string    `json:"geohash"`       // Geohash, if any.
	Timestamp     int64     `json:"timestamp"`     // Timestamp (in seconds).
	Duration      int64     `json:"duration"`      // Duration of the clip (in milliseconds).
	StorageURI    string    `json:"storageURI"`    // URI of the clip in the storage bucket.
	BroadcastID   string    `json:"broadcastID"`   // OceanMedia broadcast ID.
	Discontinuity bool      `json:"discontinuity"` // True if this clip has a discontinuity from the previous one.
	PTS           int64     `json:"pts"`           // The PTS at the start of the clip.
	Type          string    `json:"type"`          // MIME type of the clip.
	Date          time.Time `json:"date"`          // Date/time this record was created.
	datastore.NoCache
}

// Implements Copy from the Entity interface.
func (mts *MtsMediaV2) Copy(dst datastore.Entity) (datastore.Entity, error) {
	return datastore.CopyEntity(mts, dst)
}

// mtsMediaV2Key returns a datastore key for a MtsMediaV2 entity.
func mtsMediaV2Key(store datastore.Store, mid int64, clipID string) *datastore.Key {
	return store.NameKey(typeMtsMediaV2, fmt.Sprintf("%d.%s", mid, clipID))
}

// CreateMtsMediaV2 creates a new MtsMediaV2 entity.
func CreateMtsMediaV2(ctx context.Context, store datastore.Store, mts MtsMediaV2) (*MtsMediaV2, error) {
	key := mtsMediaV2Key(store, mts.MID, mts.ClipID)
	mts.Date = time.Now()
	err := store.Create(ctx, key, &mts)
	if err != nil {
		return nil, fmt.Errorf("failed to create MtsMediaV2: %w", err)
	}
	return &mts, nil
}

// GetMtsMediaV2 retrieves a MtsMediaV2 entity from the datastore.
func GetMtsMediaV2(ctx context.Context, store datastore.Store, mid int64, clipID string) (*MtsMediaV2, error) {
	key := mtsMediaV2Key(store, mid, clipID)
	mts := &MtsMediaV2{}
	err := store.Get(ctx, key, mts)
	if err != nil {
		return nil, fmt.Errorf("failed to get MtsMediaV2: %w", err)
	}
	return mts, nil
}

// DeleteMtsMediaV2 deletes a MtsMediaV2 entity from the datastore.
func DeleteMtsMediaV2(ctx context.Context, store datastore.Store, mid int64, clipID string) error {
	key := mtsMediaV2Key(store, mid, clipID)
	err := store.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to delete MtsMediaV2: %w", err)
	}
	return nil
}

// GetMtsMediaV2ByBroadcast retrieves the MtsMediaV2 entities belonging
// to a broadcast, ordered by Date, i.e. the order in which they were
// recorded.
//
// A limit of zero or less uses a default size to cover the whole
// broadcast.
func GetMtsMediaV2ByBroadcast(ctx context.Context, store datastore.Store, broadcastID string, limit int) ([]MtsMediaV2, error) {
	if broadcastID == "" {
		return nil, errors.New("empty broadcast ID")
	}
	if limit <= 0 {
		limit = maxMtsMediaV2
	}

	// NB: no key parts are declared because BroadcastID is an entity
	// field, not part of the MtsMediaV2 key (which is "<mid>.<clipID>").
	q := store.NewQuery(typeMtsMediaV2, false)
	err := q.FilterField("BroadcastID", "=", broadcastID)
	if err != nil {
		return nil, fmt.Errorf("failed to filter MtsMediaV2 by broadcast ID: %w", err)
	}
	q.Order("Date")
	q.Limit(limit)

	var media []MtsMediaV2
	_, err = store.GetAll(ctx, q, &media)
	if err != nil {
		return nil, fmt.Errorf("failed to get MtsMediaV2 for broadcast %s: %w", broadcastID, err)
	}

	// FileStore orders by key name (see https://github.com/ausocean/cloud/issues/882), which is not guaranteed to match the
	// Date, so sort explicitly. Timestamp and MID are used to break ties.
	sort.Slice(media, func(i, j int) bool {
		return mtsMediaV2Before(media[i], media[j])
	})
	return media, nil
}

// GetLatestMtsMediaV2ByBroadcast retrieves the most recently created MtsMediaV2
// entity for the given broadcast, or datastore.ErrNoSuchEntity if none exist.
func GetLatestMtsMediaV2ByBroadcast(ctx context.Context, store datastore.Store, broadcastID string) (*MtsMediaV2, error) {
	if broadcastID == "" {
		return nil, errors.New("empty broadcast ID")
	}

	q := store.NewQuery(typeMtsMediaV2, false)
	if err := q.FilterField("BroadcastID", "=", broadcastID); err != nil {
		return nil, fmt.Errorf("failed to filter MtsMediaV2 by broadcast ID: %w", err)
	}
	q.Order("-Date")
	// FileStore ignores field names in Order and applies Limit before model-layer
	// sorting (see https://github.com/ausocean/cloud/issues/882), so only limit on stores that natively order by -Date.
	if _, filestore := store.(*datastore.FileStore); !filestore {
		q.Limit(1)
	}

	var media []MtsMediaV2
	if _, err := store.GetAll(ctx, q, &media); err != nil {
		return nil, fmt.Errorf("failed to get latest MtsMediaV2 for broadcast %s: %w", broadcastID, err)
	}
	if len(media) == 0 {
		return nil, datastore.ErrNoSuchEntity
	}

	latest := media[0]
	for _, m := range media[1:] {
		if mtsMediaV2Before(latest, m) {
			latest = m
		}
	}
	return &latest, nil
}

func mtsMediaV2Before(a, b MtsMediaV2) bool {
	if !a.Date.Equal(b.Date) {
		return a.Date.Before(b.Date)
	}
	if a.Timestamp != b.Timestamp {
		return a.Timestamp < b.Timestamp
	}
	return a.MID < b.MID
}
