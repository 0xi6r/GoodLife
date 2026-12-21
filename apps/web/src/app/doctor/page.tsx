import { AppShell } from '../../components/app-shell';
import { StaffAppointments } from '../../components/staff-appointments';

export default function DoctorToday() {
  return <AppShell role="doctor" title="Today"><StaffAppointments role="doctor" /></AppShell>;
}
