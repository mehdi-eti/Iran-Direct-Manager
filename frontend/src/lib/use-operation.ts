import { useMutation, useQueryClient } from '@tanstack/react-query'
import { dashboardKey } from './api'
export function useOperation() {
  const query = useQueryClient()
  return useMutation({
    mutationFn: (operation: () => Promise<unknown>) => operation(),
    onSettled: async () => { await query.invalidateQueries({ queryKey: dashboardKey }) },
  })
}
