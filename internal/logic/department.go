package logic

import (
	"context"
	"errors"
	"time"

	"AIWorkHelper/internal/domain"
	"AIWorkHelper/internal/model"
	"AIWorkHelper/internal/svc"
	"github.com/jinzhu/copier"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Department interface {
	Soa(ctx context.Context) (resp *domain.DepartmentSoaResp, err error)
	Info(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error)
	Create(ctx context.Context, req *domain.Department) (err error)
	Edit(ctx context.Context, req *domain.Department) (err error)
	Delete(ctx context.Context, req *domain.IdPathReq) (err error)
	SetDepartmentUsers(ctx context.Context, req *domain.SetDepartmentUser) (err error)
	DepartmentUserInfo(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error)
}

type department struct {
	svcCtx *svc.ServiceContext
}

func NewDepartment(svcCtx *svc.ServiceContext) Department {
	return &department{
		svcCtx: svcCtx,
	}
}

func (l *department) Soa(ctx context.Context) (resp *domain.DepartmentSoaResp, err error) {
	deps, err := l.svcCtx.DepartmentModel.All(ctx)
	if err != nil {
		return nil, err
	}

	groupDep := make(map[string][]*domain.Department, len(deps))
	rootDep := make([]*domain.Department, 0)

	for i, _ := range deps {
		if len(deps[i].ParentPath) == 0 {
			rootDep = append(rootDep, deps[i].ToDepartment())
			continue
		}
		groupDep[deps[i].ParentPath] = append(groupDep[deps[i].ParentPath], deps[i].ToDepartment())
	}

	l.buildTree(rootDep, groupDep)

	return &domain.DepartmentSoaResp{
		Child: rootDep,
	}, nil
}

func (l *department) buildTree(rootDep []*domain.Department, groupDep map[string][]*domain.Department) {
	for i, _ := range rootDep {
		path := model.DepartmentParentPath(rootDep[i].ParentPath, rootDep[i].Id)

		data, ok := groupDep[path]
		if !ok || len(data) == 0 {
			continue
		}

		l.buildTree(data, groupDep)

		rootDep[i].Child = data
	}
}

func (l *department) Info(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	user, err := l.svcCtx.UserModel.FindOne(ctx, dep.LeaderId)
	if err != nil {
		return nil, err
	}

	var res domain.Department
	copier.Copy(&res, dep)

	res.Leader = user.Name

	return &res, nil
}

func (l *department) Create(ctx context.Context, req *domain.Department) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindByName(ctx, req.Name)
	if err != nil && err != model.ErrDepartmentNotFound {
		return err
	}
	if dep != nil {
		return errors.New("已存在该部门")
	}

	var parentPath string
	if len(req.ParentId) > 0 {
		pdep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.ParentId)
		if err != nil && err != model.ErrDepartmentNotFound {
			return err
		}
		parentPath = model.DepartmentParentPath(pdep.ParentPath, req.ParentId)
	}

	depId := primitive.NewObjectID()

	err = l.svcCtx.DepartmentModel.Insert(ctx, &model.Department{
		ID:         depId,
		Name:       req.Name,
		ParentId:   req.ParentId,
		ParentPath: parentPath,
		Level:      req.Level,
		LeaderId:   req.LeaderId,
		CreateAt:   time.Now().Unix(),
	})
	if err != nil {
		return err
	}

	// 将部门主管也添加到部门中
	return l.svcCtx.DepartmentUserModel.Insert(ctx, &model.DepartmentUser{
		DepId:  depId.Hex(),
		UserId: req.LeaderId,
	})
}

func (l *department) Edit(ctx context.Context, req *domain.Department) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id)
	if err != nil {
		return err
	}

	dep2, err := l.svcCtx.DepartmentModel.FindByName(ctx, req.Name)
	if err != nil && err != model.ErrDepartmentNotFound {
		return err
	}
	if dep2 != nil && dep2.ID.Hex() != dep.ID.Hex() {
		return errors.New("已存在该部门")
	}

	return l.svcCtx.DepartmentModel.Update(ctx, &model.Department{
		ID:       dep.ID,
		Name:     req.Name,
		ParentId: req.ParentId,
		Level:    req.Level,
		LeaderId: req.LeaderId,
	})
}

func (l *department) Delete(ctx context.Context, req *domain.IdPathReq) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id)
	if err != nil {
		if err == model.ErrDepartmentNotFound {
			return nil
		}
		return err
	}

	depUser, err := l.svcCtx.DepartmentUserModel.List(ctx, &domain.DepartmentListReq{DepId: req.Id})
	if err != nil {
		return err
	}

	if len(depUser) == 0 {
		return l.svcCtx.DepartmentModel.Delete(ctx, req.Id)
	}

	if len(depUser) > 1 || depUser[0].UserId != dep.LeaderId {
		return errors.New("该部门下还存在用户，不能删除该部门")
	}

	return l.svcCtx.DepartmentModel.Delete(ctx, req.Id)
}

func (l *department) SetDepartmentUsers(ctx context.Context, req *domain.SetDepartmentUser) (err error) {
	_, err = l.svcCtx.DepartmentModel.FindOne(ctx, req.DepId)
	if err != nil {
		return err
	}

	err = l.svcCtx.DepartmentUserModel.DeleteByDepId(ctx, req.DepId)
	if err != nil {
		return err
	}

	return l.svcCtx.DepartmentUserModel.Inserts(ctx, req.DepId, req.UserIds)
}

func (l *department) DepartmentUserInfo(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error) {
	// 根据用户ID查找用户所属的部门关联
	depUser, err := l.svcCtx.DepartmentUserModel.FindByUserId(ctx, req.Id)
	if err != nil {
		if err == model.ErrNotFound {
			return nil, errors.New("用户未关联任何部门")
		}
		return nil, errors.New("查询用户部门关联失败: " + err.Error())
	}

	// 根据部门ID查找部门信息
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, depUser.DepId)
	if err != nil {
		if err == model.ErrDepartmentNotFound {
			return nil, errors.New("用户关联的部门不存在，部门ID: " + depUser.DepId)
		}
		return nil, errors.New("查询部门信息失败，部门ID: " + depUser.DepId + ", 错误: " + err.Error())
	}

	// 查找部门负责人信息
	user, err := l.svcCtx.UserModel.FindOne(ctx, dep.LeaderId)
	if err != nil {
		// 如果找不到负责人，不影响返回部门信息
		var res domain.Department
		copier.Copy(&res, dep)
		return &res, nil
	}

	var res domain.Department
	copier.Copy(&res, dep)
	res.Leader = user.Name

	return &res, nil
}
