package glpi

import (
	"fmt"
	"strings"

	"github.com/saygik/go-userinfo/internal/entity"
)

// GetComputersByEntities возвращает компьютеры указанных организаций GLPI.
func (r *Repository) GetComputersByEntities(entityIDs []int) (computers []entity.GLPIComputer, err error) {
	if len(entityIDs) == 0 {
		return []entity.GLPIComputer{}, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(entityIDs)), ",")
	args := make([]interface{}, len(entityIDs))
	for i, id := range entityIDs {
		args[i] = id
	}

	sql := fmt.Sprintf(`
		SELECT c.id,
		       COALESCE(c.name, '') AS name,
		       c.entities_id AS entity_id,
		       COALESCE(e.completename, '') AS entity,
		       COALESCE((
		           SELECT os.name
		           FROM glpi_items_operatingsystems ios
		           INNER JOIN glpi_operatingsystems os ON os.id = ios.operatingsystems_id
		           WHERE ios.items_id = c.id AND ios.itemtype = 'Computer'
		           ORDER BY ios.id
		           LIMIT 1
		       ), '') AS os,
		       COALESCE(c.serial, '') AS serial,
		       COALESCE(c.otherserial, '') AS inventory,
		       COALESCE(CAST(c.last_inventory_update AS CHAR), '') AS inventory_date,
		       COALESCE(st.name, '') AS status
		FROM glpi_computers c
		LEFT JOIN glpi_entities e ON e.id = c.entities_id
		LEFT JOIN glpi_states st ON st.id = c.states_id
		WHERE c.is_deleted = 0
		  AND c.is_template = 0
		  AND c.entities_id IN (%s)
		ORDER BY c.name`, placeholders)

	_, err = r.db.Select(&computers, sql, args...)
	return computers, err
}
