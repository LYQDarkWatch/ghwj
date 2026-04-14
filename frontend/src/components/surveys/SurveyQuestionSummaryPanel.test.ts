// @vitest-environment jsdom

import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import SurveyQuestionSummaryPanel from "./SurveyQuestionSummaryPanel.vue";

describe("SurveyQuestionSummaryPanel", () => {
  it("renders option counts and sample text answers", () => {
    const wrapper = mount(SurveyQuestionSummaryPanel, {
      props: {
        loading: false,
        error: "",
        items: [
          {
            questionTitle: "Question 1",
            questionType: "single",
            responseCount: 2,
            optionCounts: [
              { option: "A", count: 1 },
              { option: "B", count: 1 }
            ],
            sampleAnswers: []
          },
          {
            questionTitle: "Question 2",
            questionType: "text",
            responseCount: 2,
            optionCounts: [],
            sampleAnswers: ["first feedback", "second feedback"]
          }
        ]
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-empty": { template: "<div>{{ description }}</div>", props: ["description"] },
          "a-list": { template: "<div><slot name='renderItem' :item='dataSource[0]' /><slot name='renderItem' :item='dataSource[1]' /></div>", props: ["dataSource"] },
          "a-list-item": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" }
        }
      }
    });

    expect(wrapper.text()).toContain("Question 1");
    expect(wrapper.text()).toContain("A");
    expect(wrapper.text()).toContain("Question 2");
    expect(wrapper.text()).toContain("first feedback");
  });
});
