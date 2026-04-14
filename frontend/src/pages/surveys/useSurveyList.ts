import { computed, ref } from "vue";
import { closeSurvey, copySurvey, listSurveys, publishSurvey, type SurveyListItem } from "@/api/surveys";

export interface SurveyCardViewModel {
  id: number;
  title: string;
  status: string;
  color: string;
  role: string;
  type: string;
  deadline: string;
  progress: string;
  updatedAt: string;
  shareToken: string;
}

const STATUS_LABELS: Record<SurveyListItem["status"], { text: string; color: string }> = {
  draft: { text: "草稿", color: "default" },
  scheduled: { text: "待发布", color: "gold" },
  published: { text: "进行中", color: "blue" },
  closed: { text: "已截止", color: "red" },
  archived: { text: "已归档", color: "purple" },
  deleted: { text: "已删除", color: "default" }
};

export type SurveyListTab = "all" | "draft" | "scheduled" | "active" | "closed" | "archived";

const DEFAULT_PAGE_SIZE = 20;
const PAGE_SIZE_OPTIONS = [20, 50, 100];

export function useSurveyList() {
  const items = ref<SurveyListItem[]>([]);
  const loading = ref(false);
  const error = ref("");
  const actionMessage = ref("");
  const activeTab = ref<SurveyListTab>("all");
  const keyword = ref("");
  const currentPage = ref(1);
  const pageSize = ref(DEFAULT_PAGE_SIZE);

  const filteredItems = computed(() =>
    items.value.filter((item) => {
      const matchesTab =
        activeTab.value === "all"
          ? true
          : activeTab.value === "active"
            ? item.status === "published"
            : item.status === activeTab.value;
      const normalizedKeyword = keyword.value.trim().toLowerCase();
      const matchesKeyword = normalizedKeyword ? item.title.toLowerCase().includes(normalizedKeyword) : true;

      return matchesTab && matchesKeyword;
    })
  );

  const pagination = computed(() => ({
    current: currentPage.value,
    pageSize: pageSize.value,
    total: filteredItems.value.length,
    pageSizeOptions: PAGE_SIZE_OPTIONS.map(String)
  }));

  const cards = computed<SurveyCardViewModel[]>(() =>
    filteredItems.value
      .slice((currentPage.value - 1) * pageSize.value, currentPage.value * pageSize.value)
      .map((item) => ({
      id: item.id,
      title: item.title,
      status: STATUS_LABELS[item.status].text,
      color: STATUS_LABELS[item.status].color,
      role: "创建者",
      type: item.type === "anonymous" ? "匿名问卷" : "实名问卷",
      deadline: "--",
      progress: item.type === "anonymous" ? "提交数待接入" : "应答进度待接入",
      updatedAt: `ID ${item.id}`,
      shareToken: item.shareToken
      }))
  );

  async function load() {
    loading.value = true;
    error.value = "";

    try {
      const response = await listSurveys();
      items.value = response.items;
      currentPage.value = 1;
    } catch {
      items.value = [];
      error.value = "问卷列表加载失败，请稍后重试。";
    } finally {
      loading.value = false;
    }
  }

  async function publish(id: number) {
    actionMessage.value = "";
    await publishSurvey(id, new Date().toISOString());
    actionMessage.value = "问卷已发布。";
    await load();
  }

  async function copy(id: number) {
    actionMessage.value = "";
    await copySurvey(id, 1001);
    actionMessage.value = "问卷已复制为新草稿。";
    await load();
  }

  async function close(id: number) {
    actionMessage.value = "";
    await closeSurvey(id, new Date().toISOString(), "manual_close");
    actionMessage.value = "问卷已提前截止。";
    await load();
  }

  function setActiveTab(tab: SurveyListTab) {
    activeTab.value = tab;
    currentPage.value = 1;
  }

  function setKeyword(value: string) {
    keyword.value = value;
    currentPage.value = 1;
  }

  function setPage(page: number) {
    currentPage.value = page;
  }

  function setPageSize(size: number) {
    pageSize.value = size;
    currentPage.value = 1;
  }

  return {
    activeTab,
    actionMessage,
    cards,
    close,
    copy,
    error,
    keyword,
    loading,
    load,
    pagination,
    publish
    ,
    setActiveTab,
    setKeyword,
    setPage,
    setPageSize
  };
}
