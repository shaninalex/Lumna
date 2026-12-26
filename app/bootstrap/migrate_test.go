package bootstrap_test

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"gitlab.com/shaninalex/lumna/app/platform/config"
	"gitlab.com/shaninalex/lumna/app/platform/database"
)

const (
	initVersion                 = 20261116005709
	sessionsVersion             = 20261212101000
	fractionalRanksVersion      = 20261212214500
	identityWorkspacesIdVersion = 20261221092100
	outboxVersion               = 20261226183500
)

var migrations = os.DirFS("../../resources/migrations")

func openEmptyDB() *database.DB {
	dir := GinkgoT().TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	body := "env: testing\ndatabase:\n  url: \"" + filepath.Join(dir, "lumna.db") + "\"\n"
	Expect(os.WriteFile(cfgPath, []byte(body), 0o600)).To(Succeed())

	db := database.New(config.ReadConfig(cfgPath))
	DeferCleanup(db.Close)
	return db
}

func tables(db *database.DB) []string {
	var names []string
	Expect(db.From(context.Background()).
		Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name").
		Scan(&names).Error).To(Succeed())
	return names
}

var _ = Describe("Migrator", func() {
	var (
		db       *database.DB
		migrator *database.Migrator
	)

	BeforeEach(func() {
		db = openEmptyDB()
		var err error
		migrator, err = database.NewMigrator(db.From(context.Background()), migrations)
		Expect(err).NotTo(HaveOccurred())
	})

	expectVersion := func(version uint, dirty bool) {
		GinkgoHelper()
		v, d, err := migrator.Version()
		Expect(err).NotTo(HaveOccurred())
		Expect(v).To(Equal(version))
		Expect(d).To(Equal(dirty))
	}

	It("reports no version on an empty database", func() {
		expectVersion(0, false)
	})

	It("applies every migration to an empty database", func() {
		Expect(migrator.Up()).To(Succeed())

		expectVersion(outboxVersion, false)
		Expect(tables(db)).To(ContainElements(
			"identities", "credentials", "sessions",
			"workspaces", "identity_workspaces", "projects", "workspace_invitations",
			"scopes", "stages", "work_items", "work_items_assignees",
			"journal", "notifications", "notification_recipients", "email_queue",
			"outbox",
		))
		Expect(tables(db)).NotTo(ContainElement("refresh_tokens"))
	})

	It("treats a second run as no change", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(migrator.Up()).To(Succeed())
		expectVersion(outboxVersion, false)
	})

	It("rolls everything back and can apply again", func() {
		Expect(migrator.Up()).To(Succeed())

		Expect(migrator.Down(0)).To(Succeed())
		expectVersion(0, false)
		Expect(tables(db)).To(ConsistOf("schema_migrations"), "down must drop every table up creates")

		Expect(migrator.Up()).To(Succeed())
		expectVersion(outboxVersion, false)
	})

	It("rolls back a single step", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(migrator.Down(1)).To(Succeed())
		expectVersion(identityWorkspacesIdVersion, false)
		Expect(tables(db)).NotTo(ContainElement("outbox"))
		Expect(migrator.Down(1)).To(Succeed())
		expectVersion(fractionalRanksVersion, false)
		Expect(migrator.Down(1)).To(Succeed())
		expectVersion(sessionsVersion, false)
		Expect(migrator.Down(1)).To(Succeed())
		expectVersion(initVersion, false)
		Expect(tables(db)).To(ContainElement("refresh_tokens"))
		Expect(tables(db)).NotTo(ContainElement("sessions"))
	})

	It("rolls back everything when asked for more steps than were applied", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(migrator.Down(10)).To(Succeed())
		expectVersion(0, false)
	})

	It("treats rolling back an empty database as no change", func() {
		Expect(migrator.Down(0)).To(Succeed())
		Expect(migrator.Down(1)).To(Succeed())
		expectVersion(0, false)
	})

	It("refuses to migrate a dirty database until the version is forced", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(db.From(context.Background()).Exec("UPDATE schema_migrations SET dirty = 1").Error).To(Succeed())
		expectVersion(outboxVersion, true)

		Expect(migrator.Up()).To(MatchError(ContainSubstring("Dirty database")))

		Expect(migrator.Force(outboxVersion)).To(Succeed())
		expectVersion(outboxVersion, false)
		Expect(migrator.Up()).To(Succeed())
	})

	It("migrates existing numeric stage positions and work item ranks in order", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(migrator.Down(3)).To(Succeed())
		expectVersion(sessionsVersion, false)

		raw := db.From(context.Background())
		Expect(raw.Exec(`INSERT INTO workspaces (id, title, owner_email) VALUES (1, 'ws', 'a@example.com')`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO projects (id, workspace_id, title) VALUES (1, 1, 'proj')`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO scopes (id, project_id, name) VALUES (1, 1, 'board')`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO stages (id, scope_id, name, category, position) VALUES (1, 1, 'Done', 'completed', 2.5), (2, 1, 'Todo', 'backlog', 0.5)`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO work_items (id, project_id, scope_id, stage_id, title, rank) VALUES (1, 1, 1, 2, 'Second', 1.5), (2, 1, 1, 2, 'First', 0.25)`).Error).To(Succeed())

		Expect(migrator.Up()).To(Succeed())
		expectVersion(outboxVersion, false)

		var stagePositions []struct {
			ID       int
			Position string
		}
		Expect(raw.Raw(`SELECT id, position FROM stages ORDER BY position ASC`).Scan(&stagePositions).Error).To(Succeed())
		Expect(stagePositions).To(HaveLen(2))
		Expect(stagePositions[0].ID).To(Equal(2))
		Expect(stagePositions[0].Position).To(Equal("d0000"))
		Expect(stagePositions[1].ID).To(Equal(1))
		Expect(stagePositions[1].Position).To(Equal("d0001"))

		var itemRanks []struct {
			ID   int
			Rank string
		}
		Expect(raw.Raw(`SELECT id, rank FROM work_items ORDER BY rank ASC`).Scan(&itemRanks).Error).To(Succeed())
		Expect(itemRanks).To(HaveLen(2))
		Expect(itemRanks[0].ID).To(Equal(2))
		Expect(itemRanks[0].Rank).To(Equal("d0000"))
		Expect(itemRanks[1].ID).To(Equal(1))
		Expect(itemRanks[1].Rank).To(Equal("d0001"))
	})

	It("adds an autoincrement id to identity_workspaces while preserving memberships", func() {
		Expect(migrator.Up()).To(Succeed())
		Expect(migrator.Down(2)).To(Succeed())
		expectVersion(fractionalRanksVersion, false)

		raw := db.From(context.Background())
		Expect(raw.Exec(`INSERT INTO identities (id, full_name, email, active) VALUES (1, 'Alice', 'alice@example.com', 1)`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO workspaces (id, title, owner_email) VALUES (1, 'ws1', 'alice@example.com'), (2, 'ws2', 'alice@example.com')`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO identity_workspaces (identity_id, workspace_id, role, created_at) VALUES (1, 1, 'admin', '2026-01-01 00:00:00'), (1, 2, 'member', '2026-01-02 00:00:00')`).Error).To(Succeed())

		Expect(migrator.Up()).To(Succeed())
		expectVersion(outboxVersion, false)

		var members []struct {
			ID          int
			IdentityID  int
			WorkspaceID int
			Role        string
		}
		Expect(raw.Raw(`SELECT id, identity_id, workspace_id, role FROM identity_workspaces ORDER BY id ASC`).Scan(&members).Error).To(Succeed())
		Expect(members).To(HaveLen(2))
		Expect(members[0].ID).To(Equal(1))
		Expect(members[0].IdentityID).To(Equal(1))
		Expect(members[0].WorkspaceID).To(Equal(1))
		Expect(members[0].Role).To(Equal("admin"))
		Expect(members[1].ID).To(Equal(2))
		Expect(members[1].IdentityID).To(Equal(1))
		Expect(members[1].WorkspaceID).To(Equal(2))
		Expect(members[1].Role).To(Equal("member"))

		// Unique constraint on (identity_id, workspace_id) must still hold.
		Expect(raw.Exec(`INSERT INTO identity_workspaces (identity_id, workspace_id, role) VALUES (1, 1, 'member')`).Error).To(HaveOccurred())
	})

	It("enforces outbox status and event-subscriber uniqueness constraints", func() {
		Expect(migrator.Up()).To(Succeed())

		raw := db.From(context.Background())
		Expect(raw.Exec(`INSERT INTO outbox (event_id, event_type, subscriber, payload, headers) VALUES ('evt-1', 'tracker.work_item.moved', 'journal', '{}', '{"trace_id":"t1"}')`).Error).To(Succeed())
		Expect(raw.Exec(`INSERT INTO outbox (event_id, event_type, subscriber, payload) VALUES ('evt-1', 'tracker.work_item.moved', 'notifications', '{}')`).Error).To(Succeed())

		// Duplicate (event_id, subscriber) must fail.
		Expect(raw.Exec(`INSERT INTO outbox (event_id, event_type, subscriber, payload) VALUES ('evt-1', 'tracker.work_item.moved', 'journal', '{}')`).Error).To(HaveOccurred())

		// Invalid status must fail CHECK constraint.
		Expect(raw.Exec(`INSERT INTO outbox (event_id, event_type, subscriber, payload, status) VALUES ('evt-2', 'tracker.work_item.moved', 'journal', '{}', 'unknown')`).Error).To(HaveOccurred())
	})
})
