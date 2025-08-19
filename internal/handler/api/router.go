package api

import (
	"AIWorkHelper/internal/logic"
	"AIWorkHelper/internal/svc"
)

func initHandler(svc *svc.ServiceContext) []Handler {
	// new logics
	var (
		todoLogic       = logic.NewTodo(svc)
		userLogic       = logic.NewUser(svc)
		departmentLogic = logic.NewDepartment(svc)
	)

	// new handlers
	var (
		user       = NewUser(svc, userLogic)
		department = NewDepartment(svc, departmentLogic)
		todo       = NewTodo(svc, todoLogic)
	)

	return []Handler{
		user,
		department,
		todo,
	}
}
