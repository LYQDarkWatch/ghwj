package survey

func CanEditSurvey(actor Actor, item Survey, grant AccessGrantType) bool {
	if hasRole(actor, RoleSuperAdmin, RoleSurveyAdmin) {
		return true
	}

	if item.CreatedBy == actor.UserID {
		return true
	}

	return grant == GrantCollaborator
}

func CanPublishSurvey(actor Actor, item Survey, grant AccessGrantType) bool {
	if hasRole(actor, RoleSuperAdmin, RoleSurveyAdmin) {
		return true
	}

	if item.CreatedBy == actor.UserID {
		return true
	}

	return grant == GrantCollaborator
}

func CanExportSurveyResults(actor Actor, item Survey, grant AccessGrantType, visibleOrgIDs []string) bool {
	if hasRole(actor, RoleSuperAdmin, RoleSurveyAdmin) {
		return true
	}

	if item.CreatedBy == actor.UserID {
		return true
	}

	if grant == GrantCollaborator || grant == GrantViewer {
		return true
	}

	return hasRole(actor, RoleDepartmentLeader) && len(visibleOrgIDs) > 0 && item.Type == TypeNamed
}

func CanViewAuditLog(actor Actor, item Survey) bool {
	if hasRole(actor, RoleSuperAdmin) {
		return true
	}

	if item.CreatedBy == actor.UserID {
		return true
	}

	return accessGrantForUser(item, actor.UserID) == GrantCollaborator
}

func accessGrantForUser(item Survey, userID int64) AccessGrantType {
	for _, grant := range item.AccessGrants {
		if grant.UserID == userID {
			return grant.Type
		}
	}

	return ""
}

func ResolveLeaderVisibleOrgIDs(rootOrgID string, tree []OrgNode) []string {
	visible := make([]string, 0, len(tree))
	queue := []string{rootOrgID}
	seen := map[string]struct{}{}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if _, exists := seen[current]; exists {
			continue
		}

		seen[current] = struct{}{}
		visible = append(visible, current)

		for _, node := range tree {
			if node.ParentID == current {
				queue = append(queue, node.ID)
			}
		}
	}

	return visible
}

func IsSubmissionVisibleToLeader(snapshot SubmissionOrgSnapshot, visibleOrgIDs []string) bool {
	for _, visibleOrgID := range visibleOrgIDs {
		if snapshot.OrgID == visibleOrgID {
			return true
		}
	}

	return false
}

func hasRole(actor Actor, roles ...SystemRole) bool {
	for _, existing := range actor.Roles {
		for _, required := range roles {
			if existing == required {
				return true
			}
		}
	}

	return false
}
