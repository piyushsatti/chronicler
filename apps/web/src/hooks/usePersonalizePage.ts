import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { loadPersonalization, updateMySettings } from '../adapters/personalizationAdapter.js';
import { queryKeys } from '../api/queryKeys.js';
import { useAuth } from '../context/AuthContext.js';
import { useMemberKeys } from './useFencedMutation.js';

export function usePersonalization() {
  const { isAuthenticated, memberId, sessionReady } = useAuth();
  return useQuery({
    queryKey: queryKeys.personalizationFor(memberId),
    queryFn: loadPersonalization,
    enabled: isAuthenticated && sessionReady,
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });
}

export function usePersonalizePage() {
  const queryClient = useQueryClient();
  const { memberId, isCurrentMember } = useAuth();
  const personalization = usePersonalization();
  const keys = useMemberKeys(memberId);

  const settingsMutation = useMutation({
    // A new member key detaches the observer, so sign-out drops the old save state.
    mutationKey: ['updateMySettings', memberId],
    // A retry of the same patch reuses its key; another member never does (decision web/003).
    mutationFn: async (patch: Parameters<typeof updateMySettings>[0]) => ({
      data: await updateMySettings(patch, keys.keyFor(JSON.stringify(patch))),
      account: memberId,
      payload: JSON.stringify(patch),
    }),
    onSuccess: (result) => {
      if (!isCurrentMember(result.account)) return;
      keys.release(result.payload);
      queryClient.setQueryData(
        queryKeys.personalizationFor(result.account),
        result.data,
      );
    },
  });

  const retryLoading = (): void => {
    void personalization.refetch();
  };
  return { personalization, settingsMutation, retryLoading };
}
