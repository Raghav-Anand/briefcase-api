package routes

import (
	"context"
	"time"

	internalauth "github.com/raghav-anand/briefcase-internal/auth"
	"github.com/raghav-anand/briefcase-internal/models"
	"github.com/raghav-anand/briefcase-internal/storage"
)

// DBClient is the interface satisfied by *db.Client.
// Defined here to enable test doubles without pulling Firestore into test binaries.
type DBClient interface {
	UpsertUser(ctx context.Context, claims *internalauth.Claims) error

	CreateProject(ctx context.Context, uid string, p *models.CreateProjectInput) (string, error)
	ListProjects(ctx context.Context, uid string, includeArchived bool) ([]models.Project, error)
	GetProject(ctx context.Context, uid, pid string) (*models.Project, error)
	UpdateProject(ctx context.Context, uid, pid string, updates map[string]interface{}) error
	ArchiveProject(ctx context.Context, uid, pid string) error

	ListSessions(ctx context.Context, uid, pid string, limit int, before *time.Time) ([]models.Session, error)
	GetSession(ctx context.Context, uid, pid, sid string) (*models.Session, error)
	GetToolCallLog(ctx context.Context, uid, pid, sid string) ([]models.ToolCallEntry, error)

	CreateMilestone(ctx context.Context, uid, pid string, m *models.CreateMilestoneInput) (string, error)
	ListMilestones(ctx context.Context, uid, pid string, status string) ([]models.Milestone, error)
	GetMilestone(ctx context.Context, uid, pid, mid string) (*models.Milestone, error)
	UpdateMilestone(ctx context.Context, uid, pid, mid string, updates map[string]interface{}) error
	CompleteMilestone(ctx context.Context, uid, pid, mid string) error
	UncompleteMilestone(ctx context.Context, uid, pid, mid string) error
	AddMilestoneTask(ctx context.Context, uid, pid, mid, title, repoName string) (string, error)
	CheckMilestoneTask(ctx context.Context, uid, pid, mid, taskID string, completed bool) error
	RemoveMilestoneTask(ctx context.Context, uid, pid, mid, taskID string) error

	ListDecisions(ctx context.Context, uid, pid string, limit int) ([]models.Decision, error)
	GetDecision(ctx context.Context, uid, pid, did string) (*models.Decision, error)

	CreateNote(ctx context.Context, uid, pid string, n *models.CreateNoteInput) (string, error)
	ListNotes(ctx context.Context, uid, pid string, noteType string, limit int) ([]models.Note, error)

	GetDoc(ctx context.Context, uid, pid, did string, gcs *storage.GCSClient) (*models.RepoDoc, error)
	ListDocs(ctx context.Context, uid, pid string, docType *string) ([]models.RepoDocMeta, error)

	AddRepo(ctx context.Context, uid, pid string, r *models.CreateRepoInput) (string, error)
	ListRepos(ctx context.Context, uid, pid string) ([]models.Repo, error)
	UpdateRepo(ctx context.Context, uid, pid, rid string, updates map[string]interface{}) error
	RemoveRepo(ctx context.Context, uid, pid, rid string) error
}

// Services bundles all backend dependencies shared by route handlers.
type Services struct {
	DB  DBClient
	GCS *storage.GCSClient
}
