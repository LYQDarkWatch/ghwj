export interface CurrentUser {
  id: number;
  name: string;
  orgId: string;
}

const DEMO_CURRENT_USER: CurrentUser = {
  id: 2001,
  name: "演示用户",
  orgId: "org-east"
};

export function useCurrentUser(): CurrentUser {
  return DEMO_CURRENT_USER;
}
