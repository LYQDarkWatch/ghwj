import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { useSurveyEditor } from "./useSurveyEditor";

describe("useSurveyEditor", () => {
  it("submits structured questions for draft survey creation", async () => {
    const createSpy = vi.spyOn(surveysApi, "createSurvey").mockResolvedValue({
      id: 2,
      title: "Onboarding Feedback",
      type: "named",
      status: "draft",
      shareToken: "token-2"
    });

    const model = useSurveyEditor();
    model.form.title = "Onboarding Feedback";
    model.form.description = "Phase 1 structured editor";
    model.form.type = "named";
    model.form.audienceMode = "all_named_users";
    model.form.namedUserIds = "2001,2002";
    model.form.collaboratorIds = "3001";
    model.form.viewerIds = "3002";

    model.form.questions[0].title = "How clear was the onboarding deck?";
    model.form.questions[0].type = "single";
    model.form.questions[0].isRequired = true;
    model.form.questions[0].options[0].content = "Very clear";
    model.form.questions[0].options[1].content = "Needs work";

    model.addQuestion();
    model.form.questions[1].title = "What should we improve next?";
    model.form.questions[1].type = "text";
    model.form.questions[1].textInputMode = "multi_line";
    model.form.questions[1].textMinLength = 10;
    model.form.questions[1].textMaxLength = 200;

    await model.submit();
    await nextTick();

    expect(createSpy).toHaveBeenCalledWith({
      actorId: 1001,
      title: "Onboarding Feedback",
      description: "Phase 1 structured editor",
      type: "named",
      audienceRules: [
        { type: "all_named_users" },
        { type: "named_user", targetUserId: 2001 },
        { type: "named_user", targetUserId: 2002 }
      ],
      accessGrants: [
        { userId: 3001, type: "collaborator" },
        { userId: 3002, type: "viewer" }
      ],
      questions: [
        {
          title: "How clear was the onboarding deck?",
          type: "single",
          isRequired: true,
          options: [{ content: "Very clear" }, { content: "Needs work" }]
        },
        {
          title: "What should we improve next?",
          type: "text",
          isRequired: false,
          options: [],
          textInputMode: "multi_line",
          textMinLength: 10,
          textMaxLength: 200
        }
      ]
    });
    expect(model.successMessage.value).toBe("Survey draft saved.");
    expect(model.errorMessage.value).toBe("");
  });

  it("loads existing question structure for edit mode", async () => {
    vi.spyOn(surveysApi, "getSurveyDetail").mockResolvedValue({
      id: 9,
      title: "Draft Survey",
      description: "Existing detail",
      type: "named",
      status: "draft",
      shareToken: "token-9",
      createdBy: 1001,
      questionCount: 2,
      audienceRuleCount: 2,
      accessGrantCount: 1,
      audienceRules: [],
      accessGrants: [],
      questions: [
        {
          id: 11,
          title: "Question 1",
          type: "single",
          isRequired: true,
          options: [{ id: 21, content: "A" }, { id: 22, content: "B" }]
        },
        {
          id: 12,
          title: "Question 2",
          type: "text",
          isRequired: false,
          textInputMode: "multi_line",
          textMinLength: 5,
          textMaxLength: 120,
          options: []
        }
      ]
    });

    const model = useSurveyEditor();
    await model.load(9);
    await nextTick();

    expect(model.mode.value).toBe("edit");
    expect(model.form.questions).toHaveLength(2);
    expect(model.form.questions[0]).toMatchObject({
      title: "Question 1",
      type: "single",
      isRequired: true
    });
    expect(model.form.questions[1]).toMatchObject({
      title: "Question 2",
      type: "text",
      textInputMode: "multi_line",
      textMinLength: 5,
      textMaxLength: 120
    });
  });

  it("submits structural question updates for draft surveys", async () => {
    vi.spyOn(surveysApi, "getSurveyDetail").mockResolvedValue({
      id: 9,
      title: "Draft Survey",
      description: "Existing detail",
      type: "named",
      status: "draft",
      shareToken: "token-9",
      createdBy: 1001,
      questionCount: 1,
      audienceRuleCount: 0,
      accessGrantCount: 0,
      audienceRules: [],
      accessGrants: [],
      questions: [
        {
          id: 11,
          title: "Question 1",
          type: "single",
          isRequired: true,
          options: [{ id: 21, content: "A" }, { id: 22, content: "B" }]
        }
      ]
    });
    const updateSpy = vi.spyOn(surveysApi, "updateSurvey").mockResolvedValue({
      id: 9,
      title: "Draft Survey Updated",
      description: "Updated metadata",
      status: "draft",
      audienceRuleCount: 0,
      accessGrantCount: 0
    });

    const model = useSurveyEditor();
    await model.load(9);
    model.form.title = "Draft Survey Updated";
    model.form.description = "Updated metadata";
    model.form.questions[0].options[1].content = "Better B";

    await model.submit();
    await nextTick();

    expect(updateSpy).toHaveBeenCalledWith(9, {
      actorId: 1001,
      title: "Draft Survey Updated",
      description: "Updated metadata",
      audienceRules: [],
      accessGrants: [],
      questions: [
        {
          title: "Question 1",
          type: "single",
          isRequired: true,
          options: [{ content: "A" }, { content: "Better B" }]
        }
      ]
    });
  });

  it("builds removable audience and access tags from manual inputs", () => {
    const model = useSurveyEditor();
    model.form.namedUserIds = "2001, 2002, 2001";
    model.form.namedOrgIds = "org-east, org-south, org-east";
    model.form.collaboratorIds = "3001,3002,3001";
    model.form.viewerIds = "4001,4002,4001";

    expect(model.namedUserTags.value).toEqual(["2001", "2002"]);
    expect(model.namedOrgTags.value).toEqual(["org-east", "org-south"]);
    expect(model.collaboratorTags.value).toEqual(["3001", "3002"]);
    expect(model.viewerTags.value).toEqual(["4001", "4002"]);

    model.removeNamedUserTag("2001");
    model.removeNamedOrgTag("org-east");
    model.removeCollaboratorTag("3001");
    model.removeViewerTag("4001");

    expect(model.form.namedUserIds).toBe("2002");
    expect(model.form.namedOrgIds).toBe("org-south");
    expect(model.form.collaboratorIds).toBe("3002");
    expect(model.form.viewerIds).toBe("4002");
  });
});
