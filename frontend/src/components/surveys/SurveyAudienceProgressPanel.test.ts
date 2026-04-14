// @vitest-environment jsdom

import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import SurveyAudienceProgressPanel from "./SurveyAudienceProgressPanel.vue";

describe("SurveyAudienceProgressPanel", () => {
  it("renders named audience progress items", () => {
    const wrapper = mount(SurveyAudienceProgressPanel, {
      props: {
        loading: false,
        error: "",
        surveyType: "named",
        items: [
          {
            userId: 2001,
            orgId: "org-east",
            submitted: true,
            submittedAt: "2026-04-15T10:00:00+08:00"
          },
          {
            userId: 2002,
            orgId: "org-south",
            submitted: false,
            submittedAt: ""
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

    expect(wrapper.text()).toContain("2001");
    expect(wrapper.text()).toContain("org-east");
    expect(wrapper.text()).toContain("已提交");
    expect(wrapper.text()).toContain("待提交");
  });

  it("renders anonymous survey hint instead of named audience list", () => {
    const wrapper = mount(SurveyAudienceProgressPanel, {
      props: {
        loading: false,
        error: "",
        surveyType: "anonymous",
        items: []
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /></div>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-empty": { template: "<div>{{ description }}</div>", props: ["description"] },
          "a-list": { template: "<div><slot /></div>" },
          "a-list-item": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" }
        }
      }
    });

    expect(wrapper.text()).toContain("匿名问卷不展示实名发放名单进度");
  });
});
