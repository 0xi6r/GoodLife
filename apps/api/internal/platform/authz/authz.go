package authz

import "github.com/0xi6r/GoodLife/apps/api/internal/platform/identity"

type Permission string

const (
	PatientReadOwn     Permission = "patient.read_own"
	PatientRead        Permission = "patient.read"
	PatientWrite       Permission = "patient.write"
	PatientLink        Permission = "patient.link_account"
	AppointmentOwn     Permission = "appointment.own"
	AppointmentManage  Permission = "appointment.manage"
	VisitRead          Permission = "visit.read"
	VisitWrite         Permission = "visit.write"
	VitalsWrite        Permission = "vitals.write"
	PrescriptionCreate Permission = "prescription.create"
	PrescriptionRead   Permission = "prescription.read"
	Dispense           Permission = "prescription.dispense"
	InventoryRead      Permission = "inventory.read"
	InventoryManage    Permission = "inventory.manage"
	LabOrder           Permission = "lab.order"
	LabRead            Permission = "lab.read"
	LabResultWrite     Permission = "lab.result_write"
	LabResultRelease   Permission = "lab.result_release"
	ClaimReadOwn       Permission = "claim.read_own"
	ClaimRead          Permission = "claim.read"
	ClaimManage        Permission = "claim.manage"
	TariffManage       Permission = "tariff.manage"
	UserManage         Permission = "user.manage"
	BranchManage       Permission = "branch.manage"
	AuditRead          Permission = "audit.read"
)

var rolePermissions = map[identity.Role]map[Permission]bool{
	identity.Patient:    {PatientReadOwn: true, AppointmentOwn: true, ClaimReadOwn: true},
	identity.Doctor:     {PatientRead: true, PatientWrite: true, AppointmentManage: true, VisitRead: true, VisitWrite: true, VitalsWrite: true, PrescriptionCreate: true, PrescriptionRead: true, LabOrder: true, LabRead: true, LabResultRelease: true},
	identity.Nurse:      {PatientRead: true, PatientWrite: true, PatientLink: true, AppointmentManage: true, VisitRead: true, VitalsWrite: true, LabRead: true},
	identity.Pharmacist: {PatientRead: true, PrescriptionRead: true, Dispense: true, InventoryRead: true, InventoryManage: true},
	identity.Lab:        {PatientRead: true, LabRead: true, LabResultWrite: true},
	identity.Insurance:  {ClaimRead: true, ClaimManage: true},
	identity.Admin:      {PatientLink: true, InventoryRead: true, InventoryManage: true, ClaimRead: true, ClaimManage: true, TariffManage: true, UserManage: true, BranchManage: true, AuditRead: true},
}

func Allows(role identity.Role, permission Permission) bool { return rolePermissions[role][permission] }

func List(role identity.Role) []string {
	result := make([]string, 0, len(rolePermissions[role]))
	for permission := range rolePermissions[role] {
		result = append(result, string(permission))
	}
	return result
}
