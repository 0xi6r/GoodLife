'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import { ApiState, formatDate, StatusPill, useApiData, type ApiList } from '../../../../components/api-data';
import { AppShell } from '../../../../components/app-shell';
import { apiRequest } from '../../../../lib/api';
import { RestockRequestForm } from '../../../../components/restock-request-form';

type Patient={id:string;mrn:string;first_name:string;last_name:string;dob:string;sex:string;phone:string|null;address:string|null;version:number};
type Note={id:string;author_id:string;kind:string;body:string;created_at:string};
type Diagnosis={id:string;code:string|null;description:string;type:string;created_at:string};
type Visit={id:string;patient_id:string;branch_id:string;provider_id:string;status:string;started_at:string;closed_at:string|null;notes:Note[];diagnoses:Diagnosis[]};
type Allergy={id:string;substance:string;reaction:string|null;severity:string;status:string};
type Drug={id:string;name:string;generic_name:string;form:string;strength:string|null};

const tabs=['Notes','Diagnoses','Orders','History'] as const;
type Tab=typeof tabs[number];

export default function VisitWorkspace(){
  const params=useParams<{visitId:string}>();
  const visitID=params.visitId;
  const [tab,setTab]=useState<Tab>('Notes');
  const [draft,setDraft]=useState('');
  const [note,setNote]=useState('');
  const [diagnosis,setDiagnosis]=useState('');
  const [diagnosisCode,setDiagnosisCode]=useState('');
  const [actionMessage,setActionMessage]=useState('');
  const [saving,setSaving]=useState(false);
  const [orderKind,setOrderKind]=useState<'prescription'|'lab'|''>('');
  const [drugID,setDrugID]=useState('');
  const [drugSearch,setDrugSearch]=useState('');
  const [dose,setDose]=useState('');
  const [frequency,setFrequency]=useState('');
  const [duration,setDuration]=useState('');
  const [quantity,setQuantity]=useState('');
  const [overrideReason,setOverrideReason]=useState('');
  const [selectedTest,setSelectedTest]=useState('');

  const visitData=useApiData<Visit>(`/visits/${visitID}`);
  const visit=visitData.data;
  const patientData=useApiData<Patient>(visit?`/patients/${visit.patient_id}`:'');
  const allergies=useApiData<ApiList<Allergy>>(visit?`/patients/${visit.patient_id}/allergies`:'');
  const vitals=useApiData<ApiList<Record<string,unknown>>>(visit?`/patients/${visit.patient_id}/vitals`:'');
  const drugQuery=drugSearch.split(' · ')[0].trim();
  const drugs=useApiData<ApiList<Drug>>(drugQuery.length>=2?`/drugs?q=${encodeURIComponent(drugQuery)}`:'/drugs');
  const tests=useApiData<ApiList<{id:string;code:string;name:string;specimen:string|null}>>('/lab/tests');

  async function runAction(action:()=>Promise<unknown>,success:string,reload=true){setSaving(true);setActionMessage('');try{await action();setActionMessage(success);if(reload)visitData.reload()}catch(error){setActionMessage(error instanceof Error?error.message:'The action could not be completed.')}finally{setSaving(false)}}
  function saveDraft(){return runAction(()=>apiRequest(`/visits/${visitID}/notes/draft`,{method:'PUT',body:{body:draft}}),'Draft saved.',false)}
  function addNote(){if(!note.trim()){setActionMessage('Enter a consultation note first.');return}return runAction(()=>apiRequest(`/visits/${visitID}/notes`,{method:'POST',body:{body:note}}),'Note added.').then(()=>setNote(''))}
  function addDiagnosis(){if(!diagnosis.trim()){setActionMessage('Enter a diagnosis first.');return}return runAction(()=>apiRequest(`/visits/${visitID}/diagnoses`,{method:'POST',body:{description:diagnosis,code:diagnosisCode,type:'primary'}}),'Diagnosis added.').then(()=>{setDiagnosis('');setDiagnosisCode('')})}
  async function recordVitals(event:React.FormEvent<HTMLFormElement>){event.preventDefault();const form=new FormData(event.currentTarget);const input:Record<string,number>={};for(const key of ['systolic','diastolic','heart_rate','temperature_c','spo2','weight_kg','height_cm']){const value=String(form.get(key)||'').trim();if(value)input[key]=Number(value)}if(!Object.keys(input).length){setActionMessage('Enter at least one observation.');return}await runAction(()=>apiRequest(`/visits/${visitID}/vitals`,{method:'POST',body:input}),'Observations saved.',false);vitals.reload()}
  async function createLabOrder(){if(!selectedTest){setActionMessage('Select a laboratory test.');return}await runAction(()=>apiRequest(`/visits/${visitID}/lab-orders`,{method:'POST',body:{test_ids:[selectedTest],priority:'routine'}}),'Lab order created.');setSelectedTest('');setOrderKind('')}
  async function createPrescription(){if(!drugID||!dose.trim()||!frequency.trim()||!duration||!quantity){setActionMessage('Complete all medicine and dosage fields.');return}const item={drug_id:drugID,dose:dose.trim(),frequency:frequency.trim(),duration_days:Number(duration),quantity:Number(quantity)};await runAction(async()=>{const validation=await apiRequest<{warnings:Array<{message:string;severity:string}>}>(`/visits/${visitID}/prescriptions:validate`,{method:'POST',body:{items:[item],override_reason:overrideReason}});const severe=validation.warnings.some(warning=>warning.severity==='severe');if(severe&&overrideReason.trim().length<10)throw new Error(`${validation.warnings[0].message}. Enter an override reason of at least 10 characters.`);return apiRequest(`/visits/${visitID}/prescriptions`,{method:'POST',body:{items:[item],override_reason:overrideReason}})},'Prescription issued.');setOrderKind('');setDrugID('');setDrugSearch('');setDose('');setFrequency('');setDuration('');setQuantity('');setOverrideReason('')}
  async function closeVisit(){await runAction(()=>apiRequest(`/visits/${visitID}/close`,{method:'POST'}),'Visit closed.')}

  return <AppShell role="doctor" title="Visit workspace" action={visit?.status==='open'?<button className="button button-primary" onClick={closeVisit} disabled={saving}>Close visit</button>:undefined}>
    {actionMessage&&<div className="api-alert" role="status">{actionMessage}</div>}
    <ApiState loading={visitData.loading} error={visitData.error} onRetry={visitData.reload}/>
    {visit&&<>
      <section className="patient-header card"><div className="patient-avatar large">{patientData.data?`${patientData.data.first_name[0]}${patientData.data.last_name[0]}`:'—'}</div><div><h2>{patientData.data?`${patientData.data.first_name} ${patientData.data.last_name}`:'Patient record'}</h2><p>{patientData.data?`${patientData.data.mrn} · ${formatDate(patientData.data.dob)}`:`Visit ${visit.id}`}</p></div><StatusPill value={visit.status}/></section>
      <section className="allergy-banner"><span>i</span><div><strong>ALLERGIES</strong>{allergies.loading?<p>Loading allergy record…</p>:allergies.error?<p>{allergies.error}</p>:allergies.data?.data.length?<ul>{allergies.data.data.filter(item=>item.status==='active').map(item=><li key={item.id}>{item.substance} · {item.severity}{item.reaction?` · ${item.reaction}`:''}</li>)}</ul>:<p>No active allergies recorded.</p>}</div></section>
      <div className="visit-layout"><section className="card workspace"><div className="visit-tabs">{tabs.map(item=><button className={tab===item?'active':''} onClick={()=>setTab(item)} key={item}>{item}</button>)}</div>
        {tab==='Notes'&&<div className="notes-pane"><label>Consultation note <span>saved as a signed note</span><textarea value={note} onChange={event=>setNote(event.target.value)} placeholder="Document the consultation…" rows={7} disabled={visit.status!=='open'}/></label><button className="button button-primary" onClick={addNote} disabled={saving||visit.status!=='open'}>Add clinical note</button><label className="form-field">Draft note<textarea value={draft} onChange={event=>setDraft(event.target.value)} placeholder="Save unfinished notes as a private draft…" rows={4} disabled={visit.status!=='open'}/></label><button className="button button-secondary" onClick={saveDraft} disabled={saving||visit.status!=='open'}>Save draft</button><div className="api-record-list">{visit.notes.map(item=><article className="api-record card" key={item.id}><div><strong>{item.kind==='amendment'?'Amendment':'Clinical note'}</strong><small>{formatDate(item.created_at,true)}</small><p>{item.body}</p></div></article>)}</div></div>}
        {tab==='Diagnoses'&&<div className="api-form"><div className="form-grid"><label className="form-field">Diagnosis<input value={diagnosis} onChange={event=>setDiagnosis(event.target.value)} disabled={visit.status!=='open'}/></label><label className="form-field">Code (optional)<input value={diagnosisCode} onChange={event=>setDiagnosisCode(event.target.value)} disabled={visit.status!=='open'}/></label></div><button className="button button-primary" onClick={addDiagnosis} disabled={saving||visit.status!=='open'}>Add diagnosis</button><div className="api-record-list">{visit.diagnoses.map(item=><article className="api-record card" key={item.id}><div><strong>{item.description}</strong><small>{item.code||'No code'} · {item.type}</small></div></article>)}</div></div>}
        {tab==='Orders'&&<div className="api-form"><div className="order-actions"><button className="button button-secondary" onClick={()=>setOrderKind(orderKind==='prescription'?'':'prescription')} disabled={visit.status!=='open'}>+ Prescribe</button><button className="button button-secondary" onClick={()=>setOrderKind(orderKind==='lab'?'':'lab')} disabled={visit.status!=='open'}>+ Order lab test</button></div>{orderKind==='prescription'&&<section className="card inline-form"><h3>New prescription</h3>{drugs.error&&<ApiState error={drugs.error} onRetry={drugs.reload}/>}<label className="form-field">Medicine<input list="prescription-drugs" value={drugSearch} onChange={event=>{const value=event.target.value;setDrugSearch(value);setDrugID((drugs.data?.data||[]).find(item=>`${item.name} · ${item.generic_name} ${item.strength||''}`===value)?.id||'')}} placeholder="Search facility medicines"/><datalist id="prescription-drugs">{(drugs.data?.data||[]).map(item=><option key={item.id} value={`${item.name} · ${item.generic_name} ${item.strength||''}`}/>)}</datalist></label><div className="form-grid"><label className="form-field">Dose<input value={dose} onChange={event=>setDose(event.target.value)} placeholder="e.g. 1 tablet"/></label><label className="form-field">Frequency<input value={frequency} onChange={event=>setFrequency(event.target.value)} placeholder="e.g. twice daily"/></label><label className="form-field">Duration (days)<input type="number" min="1" value={duration} onChange={event=>setDuration(event.target.value)}/></label><label className="form-field">Quantity<input type="number" min="1" value={quantity} onChange={event=>setQuantity(event.target.value)}/></label></div><label className="form-field">Allergy override reason (if needed)<input value={overrideReason} onChange={event=>setOverrideReason(event.target.value)}/></label><button className="button button-primary" onClick={createPrescription} disabled={saving}>Validate and issue</button></section>}{orderKind==='lab'&&<section className="card inline-form"><h3>New lab order</h3>{tests.error&&<ApiState error={tests.error} onRetry={tests.reload}/>}<label className="form-field">Test<select value={selectedTest} onChange={event=>setSelectedTest(event.target.value)}><option value="">Select a test</option>{(tests.data?.data||[]).map(item=><option key={item.id} value={item.id}>{item.name} ({item.code})</option>)}</select></label><button className="button button-primary" onClick={createLabOrder} disabled={saving}>Place order</button></section>}{drugSearch.trim().length>=2&&!drugs.loading&&!drugs.error&&!(drugs.data?.data||[]).length&&<p className="api-state">No matching medicine is listed for this facility.</p>}<RestockRequestForm/>{drugs.error&&<ApiState error={drugs.error} onRetry={drugs.reload}/>}</div>}
        {tab==='History'&&<div className="api-record-list">{(vitals.data?.data||[]).map((item,index)=><article className="api-record card" key={String(item.id||index)}><div><strong>Observations · {formatDate(String(item.recorded_at||''),true)}</strong><small>{Object.entries(item).filter(([key,value])=>!['id','visit_id','recorded_by','recorded_at'].includes(key)&&value!==null).map(([key,value])=>`${key.replaceAll('_',' ')}: ${value}`).join(' · ')}</small></div></article>)}{vitals.error&&<ApiState error={vitals.error} onRetry={vitals.reload}/>}<p>Visit started {formatDate(visit.started_at,true)}{visit.closed_at?` · closed ${formatDate(visit.closed_at,true)}`:''}</p></div>}
      </section><aside className="visit-sidebar"><section className="card"><h3>Record observations</h3><form className="api-form" onSubmit={recordVitals}><div className="form-grid compact-grid">{[['systolic','Systolic'],['diastolic','Diastolic'],['heart_rate','Heart rate'],['temperature_c','Temperature °C'],['spo2','SpO₂'],['weight_kg','Weight kg'],['height_cm','Height cm']].map(([name,label])=><label className="form-field" key={name}>{label}<input name={name} type="number" step="any"/></label>)}</div><button className="button button-primary" disabled={saving||visit.status!=='open'}>Save observations</button></form></section><section className="card"><h3>Visit status</h3><p><StatusPill value={visit.status}/></p><small>Opened {formatDate(visit.started_at,true)}</small><p className="muted">To close a visit, add at least one signed note and diagnosis.</p></section></aside></div>
    </>}
  </AppShell>;
}
