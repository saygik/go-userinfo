package glpi

import "github.com/saygik/go-userinfo/internal/entity"

// GetEntities возвращает все организации GLPI вместе с кешем предков.
func (r *Repository) GetEntities() (entities []entity.GLPIEntity, err error) {
	sql := `
		SELECT e.id,
		       COALESCE(e.completename, '') AS completename,
		       COALESCE(CAST(JSON_EXTRACT(e.ancestors_cache, '$.*') AS CHAR), '[]') AS ancestors
		FROM glpi_entities e
		ORDER BY e.completename`
	_, err = r.db.Select(&entities, sql)
	return entities, err
}
