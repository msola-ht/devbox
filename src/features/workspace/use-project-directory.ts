import { useEnvironmentScope } from "./environment-scope";

export function useProjectDirectory() {
  return useEnvironmentScope();
}
