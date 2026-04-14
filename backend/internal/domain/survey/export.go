package survey

import (
	"bytes"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

func (service *Service) ExportResultsWorkbook(id int64) ([]byte, error) {
	item, err := service.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	file := excelize.NewFile()
	file.SetSheetName("Sheet1", "Summary")
	submissionsSheet := "Submissions"
	file.NewSheet(submissionsSheet)

	file.SetCellValue("Summary", "A1", "Survey Title")
	file.SetCellValue("Summary", "B1", item.Title)
	file.SetCellValue("Summary", "A2", "Survey Type")
	file.SetCellValue("Summary", "B2", item.Type)
	file.SetCellValue("Summary", "A3", "Status")
	file.SetCellValue("Summary", "B3", item.Status)
	file.SetCellValue("Summary", "A4", "Submission Count")
	file.SetCellValue("Summary", "B4", len(item.Submissions))
	file.SetCellValue("Summary", "A5", "Question Count")
	file.SetCellValue("Summary", "B5", len(item.Questions))

	headers := []string{"Submission ID", "Submitter ID", "Submitter Name", "Submitted At"}
	for _, question := range item.Questions {
		headers = append(headers, question.Title)
	}
	for index, header := range headers {
		cell, cellErr := excelize.CoordinatesToCellName(index+1, 1)
		if cellErr != nil {
			return nil, cellErr
		}
		file.SetCellValue(submissionsSheet, cell, header)
	}

	for rowIndex, submission := range item.Submissions {
		rowNumber := rowIndex + 2
		file.SetCellValue(submissionsSheet, fmt.Sprintf("A%d", rowNumber), submission.ID)
		file.SetCellValue(submissionsSheet, fmt.Sprintf("B%d", rowNumber), submission.SubmitterID)
		file.SetCellValue(submissionsSheet, fmt.Sprintf("C%d", rowNumber), submission.SubmitterName)
		file.SetCellValue(submissionsSheet, fmt.Sprintf("D%d", rowNumber), submission.SubmittedAt.Format(time.RFC3339))

		answersByQuestion := make(map[string]string, len(submission.Answers))
		for _, answer := range submission.Answers {
			answersByQuestion[answer.QuestionTitle] = answer.Value
		}

		for questionIndex, question := range item.Questions {
			cell, cellErr := excelize.CoordinatesToCellName(questionIndex+5, rowNumber)
			if cellErr != nil {
				return nil, cellErr
			}
			file.SetCellValue(submissionsSheet, cell, answersByQuestion[question.Title])
		}
	}

	var buffer bytes.Buffer
	if err := file.Write(&buffer); err != nil {
		return nil, err
	}

	service.writeAuditLog(item.ID, item.CreatedBy, AuditActionExport, "export survey results", time.Now())

	return buffer.Bytes(), nil
}
