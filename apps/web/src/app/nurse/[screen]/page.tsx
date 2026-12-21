import { notFound } from 'next/navigation';
import { StaffAppointments } from '../../../components/staff-appointments';
import { AppShell } from '../../../components/app-shell';

export default function NurseFeature({ params }: { params: { screen: string } }) {
  if (params.screen !== 'appointments') notFound();
  return <AppShell role="nurse" title="Appointments"><StaffAppointments role="nurse" /></AppShell>;
}
