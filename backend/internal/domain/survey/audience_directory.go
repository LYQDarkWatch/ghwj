package survey

type AudienceDirectory interface {
	OrgIDForUser(userID int64) string
	UserIDsForOrg(orgID string) []int64
	AllNamedUserIDs() []int64
}

type StaticAudienceDirectory struct {
	userOrgIDs      map[int64]string
	orgUserIDs      map[string][]int64
	allNamedUserIDs []int64
}

func NewStaticAudienceDirectory(userOrgIDs map[int64]string, orgUserIDs map[string][]int64, allNamedUserIDs []int64) AudienceDirectory {
	clonedUserOrgIDs := make(map[int64]string, len(userOrgIDs))
	for userID, orgID := range userOrgIDs {
		clonedUserOrgIDs[userID] = orgID
	}

	clonedOrgUserIDs := make(map[string][]int64, len(orgUserIDs))
	for orgID, userIDs := range orgUserIDs {
		clonedOrgUserIDs[orgID] = append([]int64(nil), userIDs...)
	}

	return &StaticAudienceDirectory{
		userOrgIDs:      clonedUserOrgIDs,
		orgUserIDs:      clonedOrgUserIDs,
		allNamedUserIDs: append([]int64(nil), allNamedUserIDs...),
	}
}

func (directory *StaticAudienceDirectory) OrgIDForUser(userID int64) string {
	if directory == nil {
		return ""
	}
	return directory.userOrgIDs[userID]
}

func (directory *StaticAudienceDirectory) UserIDsForOrg(orgID string) []int64 {
	if directory == nil {
		return []int64{}
	}
	return append([]int64(nil), directory.orgUserIDs[orgID]...)
}

func (directory *StaticAudienceDirectory) AllNamedUserIDs() []int64 {
	if directory == nil {
		return []int64{}
	}
	return append([]int64(nil), directory.allNamedUserIDs...)
}

func newDefaultAudienceDirectory() AudienceDirectory {
	return NewStaticAudienceDirectory(
		map[int64]string{
			2001: "org-east",
			2002: "org-south",
		},
		map[string][]int64{
			"org-east":  {2001},
			"org-south": {2002},
		},
		[]int64{2001, 2002},
	)
}
