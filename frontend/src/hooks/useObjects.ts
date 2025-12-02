import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { objectAPI } from '../services/api';
import type { ObjectInput } from '../types/object';

export const useObjects = (schemaId?: string) => {
  return useQuery({
    queryKey: schemaId ? ['objects', { schemaId }] : ['objects'],
    queryFn: () => objectAPI.list(schemaId),
  });
};

export const useObject = (id: string) => {
  return useQuery({
    queryKey: ['objects', id],
    queryFn: () => objectAPI.get(id),
    enabled: !!id,
  });
};

export const useCreateObject = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: ObjectInput) => objectAPI.create(input),
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['objects'] });
      queryClient.invalidateQueries({
        queryKey: ['schemas', data.schema_id, 'objects']
      });
    },
  });
};

export const useUpdateObject = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: ObjectInput }) =>
      objectAPI.update(id, input),
    onSuccess: (data, variables) => {
      queryClient.invalidateQueries({ queryKey: ['objects'] });
      queryClient.invalidateQueries({ queryKey: ['objects', variables.id] });
      queryClient.invalidateQueries({
        queryKey: ['schemas', data.schema_id, 'objects']
      });
    },
  });
};

export const useDeleteObject = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => objectAPI.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['objects'] });
    },
  });
};

export const useObjectReferences = (id: string) => {
  return useQuery({
    queryKey: ['objects', id, 'references'],
    queryFn: () => objectAPI.getReferences(id),
    enabled: !!id,
  });
};
