// @vitest-environment jsdom

import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import SurveySubmissionPanel from "./SurveySubmissionPanel.vue";

describe("SurveySubmissionPanel", () => {
  it("renders submission items and answers", () => {
    const wrapper = mount(SurveySubmissionPanel, {
      props: {
        loading: false,
        error: "",
        items: [
          {
            submissionId: 1,
            surveyId: 2,
            submitterId: 2001,
            submitterName: "Demo User",
            submittedAt: "2026-04-15T10:00:00+08:00",
            answers: [
              { questionTitle: "Question 1", value: "A" },
              { questionTitle: "Question 2", value: "first" }
            ]
          }
        ]
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-empty": { template: "<div>{{ description }}</div>", props: ["description"] },
          "a-list": { template: "<div><slot name='renderItem' :item='dataSource[0]' /></div>", props: ["dataSource"] },
          "a-list-item": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-descriptions": { template: "<div><slot /></div>" },
          "a-descriptions-item": { template: "<div><slot /></div>" }
        }
      }
    });

    expect(wrapper.text()).toContain("Demo User");
    expect(wrapper.text()).toContain("Question 1");
    expect(wrapper.text()).toContain("first");
  });
});
