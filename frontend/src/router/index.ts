import { createRouter, createWebHistory } from "vue-router";
import AppShell from "@/shells/AppShell.vue";
import MyTodosPage from "@/pages/notifications/MyTodosPage.vue";
import MySubmissionsPage from "@/pages/submissions/MySubmissionsPage.vue";
import SurveyDetailPage from "@/pages/surveys/SurveyDetailPage.vue";
import SurveyEditorPage from "@/pages/surveys/SurveyEditorPage.vue";
import SurveyListPage from "@/pages/surveys/SurveyListPage.vue";
import SurveyAnswerPage from "@/pages/surveys/SurveyAnswerPage.vue";
import SurveyResultsPage from "@/pages/surveys/SurveyResultsPage.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      component: AppShell,
      children: [
        { path: "", redirect: "/surveys" },
        { path: "/surveys", component: SurveyListPage },
        { path: "/surveys/new", component: SurveyEditorPage },
        { path: "/surveys/:id/edit", component: SurveyEditorPage },
        { path: "/surveys/:id/fill", component: SurveyAnswerPage },
        { path: "/surveys/:id", component: SurveyDetailPage },
        { path: "/surveys/:id/results", component: SurveyResultsPage },
        { path: "/todos", component: MyTodosPage },
        { path: "/submissions", component: MySubmissionsPage }
      ]
    }
  ]
});

export default router;
