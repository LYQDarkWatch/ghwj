import { ref } from "vue";
import { exportSurveyResultsWorkbook } from "@/api/surveys";
import { mapSurveyErrorState } from "@/components/surveys/ErrorState";

export function useSurveyResultsExport() {
  const exporting = ref(false);
  const error = ref("");
  const errorState = ref<ReturnType<typeof mapSurveyErrorState> | null>(null);
  const message = ref("");

  async function exportWorkbook(id: number) {
    exporting.value = true;
    error.value = "";
    errorState.value = null;
    message.value = "";

    try {
      const { blob, filename } = await exportSurveyResultsWorkbook(id);
      const downloadURL = URL.createObjectURL(blob);
      const anchor = document.createElement("a");
      anchor.href = downloadURL;
      anchor.download = filename;
      anchor.click();
      URL.revokeObjectURL(downloadURL);
      message.value = "结果明细已开始导出。";
    } catch (caughtError) {
      errorState.value = mapSurveyErrorState(caughtError);
      error.value =
        errorState.value.code === "EXPORT_FAILED" ? "系统暂时无法导出当前问卷结果，请稍后重试。" : errorState.value.message;
    } finally {
      exporting.value = false;
    }
  }

  return {
    error,
    errorState,
    exportWorkbook,
    exporting,
    message
  };
}
