package app

import (
	"github.com/itsramaa/sihuni-go-auth/internal/repositories"
	"github.com/itsramaa/sihuni-go-auth/pkg/logger"
	"github.com/itsramaa/sihuni-go-auth/pkg/supabase"
	"gorm.io/gorm"
)

type AppRepositories struct {
	AuthRepository repositories.AuthRepository
}

func SetupRepositories(db *gorm.DB, supabaseAuth *supabase.SupabaseAuth, logger *logger.Logger) AppRepositories {
	return AppRepositories{
		AuthRepository: repositories.NewSupabaseAuthRepository(supabaseAuth, logger),
	}
}
