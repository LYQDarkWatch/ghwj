// @vitest-environment jsdom

import { describe, expect, it } from "vitest";
import { mount } from "@vue/test-utils";
import SurveyAuditLogPanel from "./SurveyAuditLogPanel.vue";

describe("SurveyAuditLogPanel", () => {
  it("renders audit log items", () => {
    const wrapper = mount(SurveyAuditLogPanel, {
      props: {
        loading: false,
        error: "",
        items: [
          {
            id: 1,
            surveyId: 2,
            actorUserId: 1001,
            actionType: "publish",
            actionSummary: "发布问卷并通知实名范围",
            createdAt: "2026-04-15T10:00:00+08:00"
          }
        ]
      },
      global: {
        stubs: {
          "a-card": { template: "<div><slot /><slot name='title' /></div>" },
          "a-alert": { template: "<div><slot />{{ message }}</div>", props: ["message"] },
          "a-empty": { template: "<div>{{ description }}</div>", props: ["description"] },
          "a-list": { template: "<div><slot name='renderItem' :item='dataSource[0]' /></div>", props: ["dataSource"] },
          "a-list-item": { template: "<div><slot /></div>" },
          "a-space": { template: "<div><slot /></div>" },
          "a-tag": { template: "<span><slot /></span>" }
        }
      }
    });

    expect(wrapper.text()).toContain("发布问卷并通知实名范围");
    expect(wrapper.text()).toContain("publish");
    expect(wrapper.text()).toContain("1001");
  });

  it("renders error state when audit logs fail to load", () => {
    const wrapper = mount(SurveyAuditLogPanel, {
      props: {
        loading: false,
        error: "你当前没有权限执行这个操作。",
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

    expect(wrapper.text()).toContain("你当前没有权限执行这个操作。");
  });
});
