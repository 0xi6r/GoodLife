import { AppShell } from '../../components/app-shell';
import { StaffAppointments } from '../../components/staff-appointments';

export default function NurseQueue() {
  return <AppShell role="nurse" title="Today’s queue"><StaffAppointments role="nurse" /></AppShell>;
}
