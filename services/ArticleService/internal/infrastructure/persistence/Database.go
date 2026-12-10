package persistence

import (
	"fmt"

	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/config"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func OpenDatabaseConnection(applicationConfig config.Config) (*gorm.DB, error) {
	databaseDSN, dsnError := applicationConfig.BuildDatabaseDSN()
	if dsnError != nil {
		return nil, dsnError
	}
	var databaseDialector gorm.Dialector
	switch applicationConfig.DatabaseDriver {
	case "mysql", "mariadb":
		databaseDialector = mysql.Open(databaseDSN)
	case "postgres", "postgresql":
		databaseDialector = postgres.Open(databaseDSN)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", applicationConfig.DatabaseDriver)
	}
	return gorm.Open(databaseDialector, &gorm.Config{})
}
