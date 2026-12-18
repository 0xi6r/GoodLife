import { FeaturePlaceholder } from '../../../../components/feature-placeholder';
const content: Record<string, [string, string]> = { labs: ['Lab results', 'Review and release results to your patients.'], prescriptions: ['Prescriptions', 'Track the dispensing status of prescriptions you have issued.'] };
export default function DoctorFeature({ params }: { params: { screen: string } }) { const [title, description] = content[params.screen] ?? ['Page not found', 'This page is not available.']; return <FeaturePlaceholder role="doctor" title={title} description={description} />; }
