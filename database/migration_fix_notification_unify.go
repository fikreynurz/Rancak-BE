package database

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

// MigrateFixNotificationUnify menstandarkan kolom user id notifikasi menjadi gt_ip_id.
// Menangani kolom warisan: user_gtip_id, user_gt_ip_id, user_g_t_i_p_i_d.
// Langkah:
// 1. Pastikan kolom gt_ip_id ada (buat jika belum).
// 2. Copy data dari kolom warisan pertama yang terisi ke gt_ip_id jika masih kosong.
// 3. Set kolom gt_ip_id NOT NULL default ”.
// 4. Drop kolom warisan lama agar tidak membingungkan.
// Idempotent: aman dipanggil berulang.
func MigrateFixNotificationUnify(db *gorm.DB) error {
	log.Println("[migration] Starting MigrateFixNotificationUnify ...")
	return db.Transaction(func(tx *gorm.DB) error {
		// Pastikan tabel ada
		var tableExists bool
		if err := tx.Raw(`SELECT COUNT(*) > 0 FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications'`).Scan(&tableExists).Error; err != nil {
			return fmt.Errorf("check notifications table failed: %w", err)
		}
		if !tableExists {
			log.Println("[migration] notifications table not found, skipping unify")
			return nil
		}

		// Cek kolom target
		var gtColExists bool
		if err := tx.Raw(`SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'gt_ip_id'`).Scan(&gtColExists).Error; err != nil {
			return fmt.Errorf("check gt_ip_id column failed: %w", err)
		}

		if !gtColExists {
			log.Println("[migration] Adding gt_ip_id column ...")
			if err := tx.Exec(`ALTER TABLE notifications ADD COLUMN gt_ip_id VARCHAR(255) NULL`).Error; err != nil {
				return fmt.Errorf("add gt_ip_id failed: %w", err)
			}
		}

		legacyCols := []string{"user_gtip_id", "user_gt_ip_id", "user_g_t_i_p_i_d"}

		// Normalisasi nilai NULL pada gt_ip_id menjadi '' sementara untuk memudahkan kondisi copy
		if err := tx.Exec(`UPDATE notifications SET gt_ip_id = '' WHERE gt_ip_id IS NULL`).Error; err != nil {
			return fmt.Errorf("normalize gt_ip_id null failed: %w", err)
		}

		// Copy berurutan berdasarkan prioritas pertama yang tersedia
		for _, col := range legacyCols {
			var exists bool
			if err := tx.Raw(`SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = ?`, col).Scan(&exists).Error; err != nil {
				return fmt.Errorf("check legacy column %s failed: %w", col, err)
			}
			if !exists {
				continue
			}
			log.Printf("[migration] Backfilling gt_ip_id from %s ...", col)
			if err := tx.Exec("UPDATE notifications SET gt_ip_id = `" + col + "` WHERE (gt_ip_id = '' OR gt_ip_id IS NULL) AND (`" + col + "` IS NOT NULL AND `" + col + "` <> '')").Error; err != nil {
				return fmt.Errorf("backfill from %s failed: %w", col, err)
			}
		}

		// Jadikan NOT NULL + default
		if err := tx.Exec(`ALTER TABLE notifications MODIFY COLUMN gt_ip_id VARCHAR(255) NOT NULL DEFAULT ''`).Error; err != nil {
			return fmt.Errorf("alter gt_ip_id constraint failed: %w", err)
		}

		// Tambahkan index jika belum ada
		var indexExists bool
		if err := tx.Raw(`SELECT COUNT(*) > 0 FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND INDEX_NAME = 'idx_notifications_gt_ip_id'`).Scan(&indexExists).Error; err != nil {
			return fmt.Errorf("check gt_ip_id index failed: %w", err)
		}
		if !indexExists {
			if err := tx.Exec(`CREATE INDEX idx_notifications_gt_ip_id ON notifications (gt_ip_id)`).Error; err != nil {
				log.Printf("[migration] warning: create index failed: %v", err)
			} else {
				log.Println("[migration] Index idx_notifications_gt_ip_id created")
			}
		}

		// Drop kolom warisan jika masih ada (opsional)
		for _, col := range legacyCols {
			var exists bool
			if err := tx.Raw(`SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = ?`, col).Scan(&exists).Error; err != nil {
				return fmt.Errorf("re-check legacy column %s failed: %w", col, err)
			}
			if exists {
				log.Printf("[migration] Dropping legacy column %s ...", col)
				if err := tx.Exec("ALTER TABLE notifications DROP COLUMN `" + col + "`").Error; err != nil {
					log.Printf("[migration] warning: drop legacy column %s failed: %v", col, err)
				}
			}
		}

		log.Println("[migration] MigrateFixNotificationUnify completed")
		return nil
	})
}
