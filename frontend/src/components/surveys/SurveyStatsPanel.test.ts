// @vitest-environment jsdom

import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import SurveyStatsPanel from "./SurveyStatsPanel.vue";

describe("SurveyStatsPanel", () => {
  it("renders summary cards and named progress details", () => {
    const wrapper = mount(SurveyStatsPanel, {
      props: {
        exporting: false,
        exportError: "",
        results: {
          surveyId: 2,
          surveyTitle: "培训反馈问卷",
          surveyType: "named",
          status: "published",
          targetCount: 12,
          submittedCount: 9,
          pendingCount: 3,
          questionCount: 6
        }
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /><slot name='extra' /></div>" },
          "a-row": { template: "<div><slot /></div>" },
          "a-col": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-progress": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" },
          "a-button": { emits: ["click"], template: "<button @click='$emit(`click`)'><slot /></button>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-list": { template: "<div><slot /></div>" },
          "a-list-item": { template: "<div><slot /></div>" }
        }
      }
    });

    expect(wrapper.text()).toContain("培训反馈问卷");
    expect(wrapper.text()).toContain("75%");
    expect(wrapper.text()).toContain("应答人数");
    expect(wrapper.text()).toContain("12");
    expect(wrapper.text()).toContain("待提交");
    expect(wrapper.text()).toContain("3");
    expect(wrapper.text()).toContain("导出 Excel");
  });

  it("renders anonymous survey hint instead of named progress list", () => {
    const wrapper = mount(SurveyStatsPanel, {
      props: {
        exporting: false,
        exportError: "",
        results: {
          surveyId: 3,
          surveyTitle: "匿名脉搏调查",
          surveyType: "anonymous",
          status: "published",
          targetCount: 0,
          submittedCount: 5,
          pendingCount: 0,
          questionCount: 4
        }
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /><slot name='extra' /></div>" },
          "a-row": { template: "<div><slot /></div>" },
          "a-col": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-progress": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" },
          "a-button": { emits: ["click"], template: "<button @click='$emit(`click`)'><slot /></button>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-list": { template: "<div><slot /></div>" },
          "a-list-item": { template: "<div><slot /></div>" }
        }
      }
    });

    expect(wrapper.text()).toContain("匿名问卷不展示实名应答进度列表");
    expect(wrapper.text()).toContain("已提交");
    expect(wrapper.text()).toContain("5");
  });

  it("emits export when the export button is clicked", async () => {
    const wrapper = mount(SurveyStatsPanel, {
      props: {
        exporting: false,
        exportError: "",
        results: {
          surveyId: 4,
          surveyTitle: "导出测试问卷",
          surveyType: "named",
          status: "closed",
          targetCount: 10,
          submittedCount: 10,
          pendingCount: 0,
          questionCount: 2
        }
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /><slot name='extra' /></div>" },
          "a-row": { template: "<div><slot /></div>" },
          "a-col": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-progress": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" },
          "a-button": { emits: ["click"], template: "<button @click='$emit(`click`)'><slot /></button>" },
          "a-alert": { template: "<div>{{ message }}</div>", props: ["message"] },
          "a-list": { template: "<div><slot /></div>" },
          "a-list-item": { template: "<div><slot /></div>" }
        }
      }
    });

    await wrapper.find("button").trigger("click");

    expect(wrapper.emitted("export")).toHaveLength(1);
  });
});
