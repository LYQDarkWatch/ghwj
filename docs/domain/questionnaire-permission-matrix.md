# Questionnaire Permission Matrix

| Action | Super Admin | Survey Admin | Collaborator | Viewer | Dept Leader | Member |
| --- | --- | --- | --- | --- | --- | --- |
| Create survey | Y | Y | N | N | N | N |
| Edit survey | Y | Y | Y | N | N | N |
| Publish survey | Y | Y | Y | N | N | N |
| Close survey early | Y | Y | Y | N | N | N |
| Archive survey | Y | Y | Y | N | N | N |
| Delete survey | Y | Y | N | N | N | N |
| View named results | Y | Y | Y | Y | Scoped | Self |
| Export results | Y | Y | Y | Y | Scoped | N |

## Notes

- Survey admins can publish across departments.
- Collaborators and viewers are assigned per survey and do not inherit global creation rights.
- Department leaders only see named-survey data within their own org subtree.
- Anonymous surveys are excluded from organization-scope leader visibility.
