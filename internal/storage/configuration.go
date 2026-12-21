package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mingzaily/mailwake/internal/fault"
)

func (s *Store) HasConfiguration(ctx context.Context) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM configuration)").Scan(&exists)
	return exists, err
}
func (s *Store) Configuration(ctx context.Context, name string) ([]byte, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx, "SELECT encrypted FROM configuration WHERE name=?", name).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return data, err
}
func (s *Store) SaveConfiguration(ctx context.Context, name string, encrypted []byte) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO configuration(name,encrypted) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET encrypted=excluded.encrypted", name, encrypted)
	return err
}

// SaveConfigurationRevision replaces a configuration only while its revision is unchanged.
// Revision 0 creates it.
func (s *Store) SaveConfigurationRevision(ctx context.Context, name string, encrypted []byte, revision int64) error {
	query, args := "UPDATE configuration SET encrypted=?,revision=revision+1 WHERE name=? AND revision=?", []any{encrypted, name, revision}
	if revision == 0 {
		query, args = "INSERT INTO configuration(encrypted,name) VALUES(?,?) ON CONFLICT(name) DO NOTHING", args[:2]
	}
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fault.New("settings_conflict")
	}
	return nil
}

// SaveDelivery commits configuration, enqueue privacy policy and queued metadata
// removal atomically. The enqueue policy also covers watcher batches already in flight.
func (s *Store) SaveDelivery(ctx context.Context, encrypted []byte, preview, channel string, clearPreview bool, revision int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := saveDelivery(ctx, tx, DeliveryChange{Encrypted: encrypted, Preview: preview, Channel: channel, ClearPreview: clearPreview, Revision: revision}); err != nil {
		return err
	}
	return tx.Commit()
}

// DeliveryChange carries the encrypted configuration and its enqueue policy in one transaction.
type DeliveryChange struct {
	Encrypted        []byte
	Preview, Channel string
	ClearPreview     bool
	Revision         int64
}

func saveDelivery(ctx context.Context, tx *sql.Tx, change DeliveryChange) error {
	encrypted, preview, channel, clearPreview, revision := change.Encrypted, change.Preview, change.Channel, change.ClearPreview, change.Revision
	var err error
	var current int64
	err = tx.QueryRowContext(ctx, "SELECT revision FROM configuration WHERE name='delivery'").Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if current != revision {
		return fault.New("settings_conflict")
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO configuration(name,encrypted) VALUES('delivery',?) ON CONFLICT(name) DO UPDATE SET encrypted=excluded.encrypted,revision=configuration.revision+1", encrypted); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO settings(name,value) VALUES('delivery_preview',?) ON CONFLICT(name) DO UPDATE SET value=excluded.value", preview); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO settings(name,value) VALUES('delivery_channel',?) ON CONFLICT(name) DO UPDATE SET value=excluded.value", channel); err != nil {
		return err
	}
	if clearPreview {
		if _, err := tx.ExecContext(ctx, "UPDATE outbox SET payload=json_remove(payload,'$.sender','$.sender_name','$.recipients','$.subject','$.code') WHERE state<>'accepted'"); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) SetDeliveryChannel(ctx context.Context, channel string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO settings(name,value) VALUES('delivery_channel',?) ON CONFLICT(name) DO UPDATE SET value=excluded.value", channel)
	return err
}
