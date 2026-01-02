package services

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v4"
	"github.com/wanloq/pro_teams/backend/models"
)

type ProjectService struct {
	db *pgx.Conn
}

func NewProjectService(db *pgx.Conn) *ProjectService {
	return &ProjectService{db: db}
}

func (ps *ProjectService) CreateProject(name string, description string, createdBy int) (*models.Project, error) {
	project := &models.Project{
		Name:        name,
		Description: description,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
	}

	_, err := ps.db.Exec("INSERT INTO projects (name, description, created_by, created_at) VALUES ($1, $2, $3, $4)",
		project.Name, project.Description, project.CreatedBy, project.CreatedAt)
	if err != nil {
		return nil, err
	}

	return project, nil
}

func (ps *ProjectService) GetProjectByID(id int) (*models.Project, error) {
	project := &models.Project{}
	err := ps.db.QueryRow("SELECT id, name, description, created_by, created_at FROM projects WHERE id = $1", id).
		Scan(&project.ID, &project.Name, &project.Description, &project.CreatedBy, &project.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return project, nil
}

func (ps *ProjectService) AddMemberToProject(projectID int, userID int, role string) error {
	_, err := ps.db.Exec("INSERT INTO project_members (project_id, user_id, role) VALUES ($1, $2, $3)",
		projectID, userID, role)
	return err
}

func (ps *ProjectService) GetProjectMembers(projectID int) ([]models.User, error) {
	rows, err := ps.db.Query("SELECT u.id, u.email, u.name, pm.role FROM users u JOIN project_members pm ON u.id = pm.user_id WHERE pm.project_id = $1", projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.Role); err != nil {
			return nil, err
		}
		members = append(members, user)
	}
	return members, nil
}
