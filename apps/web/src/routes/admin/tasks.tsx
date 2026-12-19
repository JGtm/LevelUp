/**
 * Route /admin/tasks — Tâches : suivi et gestion des tâches de fond du poste (préparation des rejeux 3D).
 */
import { createFileRoute } from '@tanstack/react-router'
import { AdminTasksPage } from '@/features/admin/tasks/AdminTasksPage'

export const Route = createFileRoute('/admin/tasks')({
  component: AdminTasksPage,
})
