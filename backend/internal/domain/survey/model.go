package survey

func SubmissionModeForSurvey(item Survey) SubmissionMode {
	if item.Type == TypeAnonymous {
		return SubmissionModeCreateNew
	}

	if item.AllowNamedResubmit {
		return SubmissionModeOverwriteLatest
	}

	return SubmissionModeSingleOnly
}

func DraftStorageModeForSurvey(item Survey) DraftStorageMode {
	if item.Type == TypeNamed {
		return DraftStorageServer
	}

	return DraftStorageLocalOnly
}

func NewSubmissionOrgSnapshot(orgID string, orgName string) SubmissionOrgSnapshot {
	return SubmissionOrgSnapshot{
		OrgID:   orgID,
		OrgName: orgName,
	}
}

func DeduplicateAudienceRecipients(recipients []AudienceRecipient) []AudienceRecipient {
	seen := make(map[int64]struct{}, len(recipients))
	deduplicated := make([]AudienceRecipient, 0, len(recipients))

	for _, recipient := range recipients {
		if _, exists := seen[recipient.UserID]; exists {
			continue
		}

		seen[recipient.UserID] = struct{}{}
		deduplicated = append(deduplicated, recipient)
	}

	return deduplicated
}
