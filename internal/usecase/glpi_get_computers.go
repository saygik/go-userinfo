package usecase

import (
	"encoding/json"
	"sort"

	"github.com/saygik/go-userinfo/internal/entity"
)

// glpiSelfServiceProfileID — профиль GLPI «Самообслуживание».
// Он не даёт доступа к инвентарю организаций.
const glpiSelfServiceProfileID = 6

// glpiTopLevelEntityMaxID — граница организаций верхнего уровня.
// Организации с id от 1 до 6 показываются в фильтре, id = 0 — корень
// (все организации), поэтому в фильтр не попадает.
const glpiTopLevelEntityMaxID = 7

// GetGLPIComputers возвращает компьютеры организаций, доступных
// пользователю по его профилям GLPI (кроме самообслуживания).
func (u *UseCase) GetGLPIComputers(user string) (entity.GLPIComputersResult, error) {
	result := entity.GLPIComputersResult{
		Entities:  []entity.GLPIEntityFilter{},
		Computers: []entity.GLPIComputer{},
	}

	glpiUser, err := u.glpi.GetUserByName(user)
	if err != nil {
		return result, u.Error("вы не найдены в системе GLPI")
	}

	profiles, err := u.glpi.GetUserProfiles(glpiUser.Id)
	if err != nil || len(profiles) == 0 {
		return result, u.Error("ваш профиль не найден в системе GLPI")
	}

	entities, err := u.glpi.GetEntities()
	if err != nil {
		return result, u.Error("ошибка получения организаций GLPI")
	}

	accessible := glpiAccessibleEntities(profiles, entities)
	if len(accessible) == 0 {
		return result, nil
	}

	// В фильтре показываем организации верхнего уровня целиком: саму
	// организацию и доступные нижестоящие. Поэтому компьютеры выбираем по
	// объединению доступных id и id организаций из фильтра.
	filters := glpiFilterEntities(accessible, entities)
	entitySet := make(map[int]bool, len(accessible)+len(filters))
	for _, one := range accessible {
		entitySet[one.Id] = true
	}
	for _, one := range filters {
		entitySet[one.Id] = true
	}
	entityIDs := make([]int, 0, len(entitySet))
	for id := range entitySet {
		entityIDs = append(entityIDs, id)
	}
	sort.Ints(entityIDs)

	computers, err := u.glpi.GetComputersByEntities(entityIDs)
	if err != nil {
		return result, u.Error("ошибка получения компьютеров GLPI")
	}

	result.Entities = filters
	result.Computers = computers
	return result, nil
}

// glpiAccessibleEntities оставляет организации, доступные хотя бы одному
// профилю пользователя. Рекурсивный профиль даёт доступ к своей организации
// и всем её потомкам (по ancestors_cache).
func glpiAccessibleEntities(profiles []entity.GLPIUserProfile, entities []entity.GLPIEntity) []entity.GLPIEntity {
	allowed := make(map[int]bool)

	for _, profile := range profiles {
		if profile.Id == glpiSelfServiceProfileID {
			continue
		}
		allowed[profile.Eid] = true
		if !profile.Recursive {
			continue
		}
		for _, one := range entities {
			if one.Id == profile.Eid {
				continue
			}
			var ancestors []int
			if json.Unmarshal([]byte(one.Ancestors), &ancestors) != nil {
				continue
			}
			for _, ancestor := range ancestors {
				if ancestor == profile.Eid {
					allowed[one.Id] = true
					break
				}
			}
		}
	}

	result := make([]entity.GLPIEntity, 0, len(allowed))
	for _, one := range entities {
		if allowed[one.Id] {
			result = append(result, one)
		}
	}
	return result
}

// glpiFilterEntities строит список организаций верхнего уровня для фильтра.
// Каждая организация содержит свои доступные id и id нижестоящих организаций,
// чтобы фильтр показывал компьютеры самой организации и всех её потомков.
// Сама организация верхнего уровня включается всегда, даже если напрямую
// недоступна, — иначе её собственные компьютеры пропали бы из фильтра.
func glpiFilterEntities(accessible []entity.GLPIEntity, all []entity.GLPIEntity) []entity.GLPIEntityFilter {
	if len(accessible) == 0 {
		return []entity.GLPIEntityFilter{}
	}

	byID := make(map[int]entity.GLPIEntity, len(all))
	for _, one := range all {
		byID[one.Id] = one
	}

	groups := make(map[int]*entity.GLPIEntityFilter)
	order := make([]int, 0, len(accessible))

	for _, one := range accessible {
		topID := glpiTopLevelEntityID(one)
		if topID == 0 {
			continue
		}
		top, ok := byID[topID]
		if !ok {
			continue
		}
		group, ok := groups[topID]
		if !ok {
			group = &entity.GLPIEntityFilter{
				Id:           topID,
				Completename: top.Completename,
				// Сама организация верхнего уровня включается всегда.
				EntityIDs: []int{topID},
			}
			groups[topID] = group
			order = append(order, topID)
		}
		if one.Id != topID {
			group.EntityIDs = append(group.EntityIDs, one.Id)
		}
	}

	result := make([]entity.GLPIEntityFilter, 0, len(order))
	for _, id := range order {
		result = append(result, *groups[id])
	}
	return result
}

// glpiTopLevelEntityID возвращает организацию верхнего уровня (1..6)
// для указанной организации. Для корневой (id = 0) возвращает 0.
func glpiTopLevelEntityID(one entity.GLPIEntity) int {
	if one.Id > 0 && one.Id < glpiTopLevelEntityMaxID {
		return one.Id
	}

	var ancestors []int
	if json.Unmarshal([]byte(one.Ancestors), &ancestors) != nil {
		return 0
	}

	topID := 0
	for _, id := range ancestors {
		if id > 0 && id < glpiTopLevelEntityMaxID {
			if topID == 0 || id < topID {
				topID = id
			}
		}
	}
	return topID
}
