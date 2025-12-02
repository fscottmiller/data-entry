import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { schemaAPI } from '../services/api';
import type { SchemaInput } from '../types/schema';

export const useSchemas = () => {
  return useQuery({
    queryKey: ['schemas'],
    queryFn: schemaAPI.list,
  });
};

export const useSchema = (id: string) => {
  return useQuery({
    queryKey: ['schemas', id],
    queryFn: () => schemaAPI.get(id),
    enabled: !!id,
  });
};

export const useCreateSchema = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: SchemaInput) => schemaAPI.create(input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['schemas'] });
    },
  });
};

export const useUpdateSchema = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: SchemaInput }) =>
      schemaAPI.update(id, input),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ['schemas'] });
      queryClient.invalidateQueries({ queryKey: ['schemas', variables.id] });
    },
  });
};

export const useDeleteSchema = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (id: string) => schemaAPI.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['schemas'] });
    },
  });
};

export const useSchemaObjects = (schemaId: string) => {
  return useQuery({
    queryKey: ['schemas', schemaId, 'objects'],
    queryFn: () => schemaAPI.getObjects(schemaId),
    enabled: !!schemaId,
  });
};
