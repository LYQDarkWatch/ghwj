// @vitest-environment jsdom

import { describe, expect, it, vi, beforeEach } from "vitest";
import { mount } from "@vue/test-utils";
import { nextTick, ref } from "vue";
import type { SurveyResults } from "@/api/surveys";
import SurveyResultsPage from "./SurveyResultsPage.vue";

const routeMock = {
  params: {
    id: "9"
  }
};

const resultsLoad = vi.fn();
const questionSummaryLoad = vi.fn();
const audienceProgressLoad = vi.fn();
const submissionLoad = vi.fn();
const auditLoad = vi.fn();
const exportWorkbook = vi.fn();
const resultsLoading = ref(false);
const questionSummaryLoading = ref(false);
const audienceProgressLoading = ref(false);
const submissionLoading = ref(false);
const auditLoading = ref(false);
const resultsState = ref<SurveyResults>({
  surveyId: 9,
  surveyTitle: "结果联动问卷",
  surveyType: "named",
  status: "published",
  targetCount: 2,
  submittedCount: 1,
  pendingCount: 1,
  questionCount: 2
});

vi.mock("vue-router", () => ({
  useRoute: () => routeMock
}));

vi.mock("./useSurveyResults", () => ({
  useSurveyResults: () => ({
    error: ref(""),
    load: resultsLoad,
    loading: resultsLoading,
    results: resultsState
  })
}));

vi.mock("./useSurveyQuestionSummaries", () => ({
  useSurveyQuestionSummaries: () => ({
    error: ref(""),
    items: ref([{ questionTitle: "Question 1", questionType: "single", responseCount: 1, optionCounts: [], sampleAnswers: [] }]),
    load: questionSummaryLoad,
    loading: questionSummaryLoading
  })
}));

vi.mock("./useSurveyAudienceProgress", () => ({
  useSurveyAudienceProgress: () => ({
    error: ref(""),
    items: ref([{ userId: 2001, orgId: "org-east", submitted: true, submittedAt: "2026-04-15T10:00:00+08:00" }]),
    load: audienceProgressLoad,
    loading: audienceProgressLoading
  })
}));

vi.mock("./useSurveyResultSubmissions", () => ({
  useSurveyResultSubmissions: () => ({
    error: ref(""),
    items: ref([{ submissionId: 1, surveyId: 9, submitterId: 2001, submitterName: "Demo User", submittedAt: "2026-04-15T10:00:00+08:00", answers: [] }]),
    load: submissionLoad,
    loading: submissionLoading
  })
}));

vi.mock("./useSurveyAuditLogs", () => ({
  useSurveyAuditLogs: () => ({
    error: ref(""),
    items: ref([{ id: 1, surveyId: 9, actorUserId: 1001, actionType: "publish", actionSummary: "publish survey", createdAt: "2026-04-15T10:00:00+08:00" }]),
    load: auditLoad,
    loading: auditLoading
  })
}));

vi.mock("./useSurveyResultsExport", () => ({
  useSurveyResultsExport: () => ({
    error: ref(""),
    exportWorkbook,
    exporting: ref(false),
    message: ref("")
  })
}));

describe("SurveyResultsPage", () => {
  beforeEach(() => {
    resultsLoad.mockReset();
    questionSummaryLoad.mockReset();
    audienceProgressLoad.mockReset();
    submissionLoad.mockReset();
    auditLoad.mockReset();
    exportWorkbook.mockReset();
    resultsLoading.value = false;
    resultsState.value = {
      surveyId: 9,
      surveyTitle: "结果联动问卷",
      surveyType: "named",
      status: "published",
      targetCount: 2,
      submittedCount: 1,
      pendingCount: 1,
      questionCount: 2
    };
    questionSummaryLoading.value = false;
    audienceProgressLoading.value = false;
    submissionLoading.value = false;
    auditLoading.value = false;
  });

  it("loads all result-page data sources for the route survey id", async () => {
    mount(SurveyResultsPage, {
      global: {
        stubs: {
          "a-space": { template: "<div><slot /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-spin": { template: "<div><slot /></div>" },
          SurveyStatsPanel: { template: "<div>{{ results.surveyTitle }}</div>", props: ["results", "exporting", "exportError"] },
          SurveyQuestionSummaryPanel: { template: "<div>{{ items[0].questionTitle }}</div>", props: ["items", "loading", "error"] },
          SurveyAudienceProgressPanel: { template: "<div>{{ items[0].userId }} {{ surveyType }}</div>", props: ["items", "loading", "error", "surveyType"] },
          SurveySubmissionPanel: { template: "<div>{{ items[0].submitterName }}</div>", props: ["items", "loading", "error"] },
          SurveyAuditLogPanel: { template: "<div>{{ items[0].actionType }}</div>", props: ["items", "loading", "error"] }
        }
      }
    });

    await nextTick();

    expect(resultsLoad).toHaveBeenCalledWith(9);
    expect(questionSummaryLoad).toHaveBeenCalledWith(9);
    expect(audienceProgressLoad).toHaveBeenCalledWith(9);
    expect(submissionLoad).toHaveBeenCalledWith(9);
    expect(auditLoad).toHaveBeenCalledWith(9);
  });

  it("forwards export from the stats panel to the export composable", async () => {
    const wrapper = mount(SurveyResultsPage, {
      global: {
        stubs: {
          "a-space": { template: "<div><slot /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-spin": { template: "<div><slot /></div>" },
          SurveyStatsPanel: {
            template: "<button @click='$emit(`export`)'>export</button>",
            props: ["results", "exporting", "exportError"],
            emits: ["export"]
          },
          SurveyQuestionSummaryPanel: true,
          SurveyAudienceProgressPanel: true,
          SurveySubmissionPanel: true,
          SurveyAuditLogPanel: true
        }
      }
    });

    await wrapper.find("button").trigger("click");

    expect(exportWorkbook).toHaveBeenCalledWith(9);
  });

  it("keeps the page spinner active while any result subsection is still loading", () => {
    questionSummaryLoading.value = true;

    const wrapper = mount(SurveyResultsPage, {
      global: {
        stubs: {
          "a-space": { template: "<div><slot /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-spin": { template: "<div>{{ spinning }}</div>", props: ["spinning"] },
          SurveyStatsPanel: true,
          SurveyQuestionSummaryPanel: true,
          SurveyAudienceProgressPanel: true,
          SurveySubmissionPanel: true,
          SurveyAuditLogPanel: true
        }
      }
    });

    expect(wrapper.text()).toContain("true");
  });

  it("skips named audience-progress loading for anonymous surveys", async () => {
    resultsState.value = {
      surveyId: 9,
      surveyTitle: "匿名结果联动问卷",
      surveyType: "anonymous",
      status: "published",
      targetCount: 0,
      submittedCount: 2,
      pendingCount: 0,
      questionCount: 2
    };

    mount(SurveyResultsPage, {
      global: {
        stubs: {
          "a-space": { template: "<div><slot /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-spin": { template: "<div><slot /></div>" },
          SurveyStatsPanel: true,
          SurveyQuestionSummaryPanel: true,
          SurveyAudienceProgressPanel: true,
          SurveySubmissionPanel: true,
          SurveyAuditLogPanel: true
        }
      }
    });

    await nextTick();

    expect(audienceProgressLoad).not.toHaveBeenCalled();
  });
});
