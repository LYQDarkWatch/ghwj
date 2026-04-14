import { describe, expect, it, vi } from "vitest";
import { nextTick } from "vue";
import * as surveysApi from "@/api/surveys";
import { useSurveyList } from "./useSurveyList";

describe("useSurveyList", () => {
  it("loads survey cards from api", async () => {
    vi.spyOn(surveysApi, "listSurveys").mockResolvedValue({
      items: [
        {
          id: 1,
          title: "员工满意度调查",
          type: "anonymous",
          status: "draft",
          shareToken: "abc123"
        }
      ],
      page: {
        current: 1,
        pageSize: 20,
        total: 1
      }
    });

    const model = useSurveyList();
    await model.load();
    await nextTick();

    expect(model.cards.value).toHaveLength(1);
    expect(model.cards.value[0].title).toBe("员工满意度调查");
    expect(model.error.value).toBe("");
  });

  it("surfaces api error in view model", async () => {
    vi.spyOn(surveysApi, "listSurveys").mockRejectedValue(new Error("network"));

    const model = useSurveyList();
    await model.load();
    await nextTick();

    expect(model.cards.value).toHaveLength(0);
    expect(model.error.value).toBe("问卷列表加载失败，请稍后重试。");
  });

  it("publishes, copies, and closes a survey then refreshes list", async () => {
    const listSpy = vi
      .spyOn(surveysApi, "listSurveys")
      .mockResolvedValue({
        items: [
          {
            id: 1,
            title: "员工满意度调查",
            type: "anonymous",
            status: "draft",
            shareToken: "abc123"
          }
        ],
        page: {
          current: 1,
          pageSize: 20,
          total: 1
        }
      });
    vi.spyOn(surveysApi, "publishSurvey").mockResolvedValue({ id: 1, status: "published" });
    vi.spyOn(surveysApi, "copySurvey").mockResolvedValue({
      id: 2,
      title: "员工满意度调查",
      type: "anonymous",
      status: "draft",
      shareToken: "copy123"
    });
    vi.spyOn(surveysApi, "closeSurvey").mockResolvedValue({ id: 1, status: "closed" });

    const model = useSurveyList();
    await model.publish(1);
    await model.copy(1);
    await model.close(1);
    await nextTick();

    expect(listSpy).toHaveBeenCalledTimes(3);
    expect(model.actionMessage.value).toBe("问卷已提前截止。");
  });

  it("filters cards by tab and keyword", async () => {
    vi.spyOn(surveysApi, "listSurveys").mockResolvedValue({
      items: [
        { id: 1, title: "员工满意度调查", type: "anonymous", status: "draft", shareToken: "a1" },
        { id: 2, title: "培训反馈问卷", type: "named", status: "published", shareToken: "a2" },
        { id: 3, title: "培训签到回收", type: "named", status: "closed", shareToken: "a3" }
      ],
      page: {
        current: 1,
        pageSize: 20,
        total: 3
      }
    });

    const model = useSurveyList();
    await model.load();
    await nextTick();

    model.setActiveTab("active");
    expect(model.cards.value).toHaveLength(1);
    expect(model.cards.value[0].title).toBe("培训反馈问卷");

    model.setActiveTab("all");
    model.setKeyword("培训");
    expect(model.cards.value).toHaveLength(2);
    expect(model.cards.value.map((item) => item.title)).toEqual(["培训反馈问卷", "培训签到回收"]);
  });

  it("paginates filtered cards with configurable page size", async () => {
    vi.spyOn(surveysApi, "listSurveys").mockResolvedValue({
      items: Array.from({ length: 25 }, (_, index) => ({
        id: index + 1,
        title: `问卷 ${index + 1}`,
        type: index % 2 === 0 ? "anonymous" : "named",
        status: "draft",
        shareToken: `token-${index + 1}`
      })),
      page: {
        current: 1,
        pageSize: 20,
        total: 25
      }
    });

    const model = useSurveyList();
    await model.load();
    await nextTick();

    expect(model.cards.value).toHaveLength(20);
    expect(model.pagination.value).toMatchObject({
      current: 1,
      pageSize: 20,
      total: 25
    });

    model.setPage(2);
    expect(model.cards.value).toHaveLength(5);
    expect(model.cards.value[0].title).toBe("问卷 21");

    model.setPageSize(50);
    expect(model.cards.value).toHaveLength(25);
    expect(model.pagination.value.current).toBe(1);
  });
});
