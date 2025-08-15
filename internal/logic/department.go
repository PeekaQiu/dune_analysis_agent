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

// Soa 获取部门SOA信息业务逻辑
func (l *department) Soa(ctx context.Context) (resp *domain.DepartmentSoaResp, err error) {
	deps, err := l.svcCtx.DepartmentModel.All(ctx) // 获取所有部门数据
	if err != nil {
		return nil, err
	}

	groupDep := make(map[string][]*domain.Department, len(deps)) // 按父路径分组的部门映射
	rootDep := make([]*domain.Department, 0)                     // 根部门列表

	for i, _ := range deps {
		if len(deps[i].ParentPath) == 0 { // 根部门（没有父路径）
			rootDep = append(rootDep, deps[i].ToDepartment())
			continue
		}
		// 按父路径分组子部门
		groupDep[deps[i].ParentPath] = append(groupDep[deps[i].ParentPath], deps[i].ToDepartment())
	}

	l.buildTree(rootDep, groupDep) // 构建部门树结构

	return &domain.DepartmentSoaResp{
		Child: rootDep, // 返回根部门列表
	}, nil
}

// buildTree 递归构建部门树结构
func (l *department) buildTree(rootDep []*domain.Department, groupDep map[string][]*domain.Department) {
	for i, _ := range rootDep {
		path := model.DepartmentParentPath(rootDep[i].ParentPath, rootDep[i].Id) // 构建当前部门的路径

		data, ok := groupDep[path] // 查找当前部门的子部门
		if !ok || len(data) == 0 {
			continue // 没有子部门，跳过
		}

		l.buildTree(data, groupDep) // 递归构建子部门树

		rootDep[i].Child = data // 设置子部门
	}
}

// Info 获取部门详情业务逻辑
func (l *department) Info(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id) // 根据ID查找部门
	if err != nil {
		return nil, err
	}

	user, err := l.svcCtx.UserModel.FindOne(ctx, dep.LeaderId) // 查找部门负责人信息
	if err != nil {
		return nil, err
	}

	var res domain.Department
	copier.Copy(&res, dep) // 复制部门数据

	res.Leader = user.Name // 设置负责人姓名

	return &res, nil
}

// Create 创建部门业务逻辑
func (l *department) Create(ctx context.Context, req *domain.Department) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindByName(ctx, req.Name) // 检查部门名称是否已存在
	if err != nil && err != model.ErrDepartmentNotFound {
		return err
	}
	if dep != nil {
		return errors.New("已存在该部门") // 部门名称重复
	}

	var parentPath string
	if len(req.ParentId) > 0 { // 如果有父部门
		pdep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.ParentId) // 查找父部门
		if err != nil && err != model.ErrDepartmentNotFound {
			return err
		}
		parentPath = model.DepartmentParentPath(pdep.ParentPath, req.ParentId) // 构建父路径
	}

	depId := primitive.NewObjectID() // 生成新的部门ID

	err = l.svcCtx.DepartmentModel.Insert(ctx, &model.Department{ // 插入新部门到数据库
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

// Edit 更新部门业务逻辑
func (l *department) Edit(ctx context.Context, req *domain.Department) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id) // 查找要更新的部门
	if err != nil {
		return err
	}

	dep2, err := l.svcCtx.DepartmentModel.FindByName(ctx, req.Name) // 检查新名称是否重复
	if err != nil && err != model.ErrDepartmentNotFound {
		return err
	}
	if dep2 != nil && dep2.ID.Hex() != dep.ID.Hex() {
		return errors.New("已存在该部门") // 名称重复且不是当前部门
	}

	return l.svcCtx.DepartmentModel.Update(ctx, &model.Department{ // 更新部门信息
		ID:       dep.ID,
		Name:     req.Name,
		ParentId: req.ParentId,
		Level:    req.Level,
		LeaderId: req.LeaderId,
	})
}

// Delete 删除部门业务逻辑
func (l *department) Delete(ctx context.Context, req *domain.IdPathReq) (err error) {
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, req.Id) // 查找要删除的部门
	if err != nil {
		if err == model.ErrDepartmentNotFound {
			return nil // 部门不存在，视为删除成功
		}
		return err
	}

	depUser, err := l.svcCtx.DepartmentUserModel.List(ctx, &domain.DepartmentListReq{DepId: req.Id}) // 查找部门下的用户
	if err != nil {
		return err
	}

	if len(depUser) == 0 { // 部门下没有用户，可以直接删除
		return l.svcCtx.DepartmentModel.Delete(ctx, req.Id)
	}

	if len(depUser) > 1 || depUser[0].UserId != dep.LeaderId { // 部门下有其他用户（非负责人）
		return errors.New("该部门下还存在用户，不能删除该部门")
	}

	return l.svcCtx.DepartmentModel.Delete(ctx, req.Id) // 只有负责人，可以删除
}

// SetDepartmentUsers 设置部门用户业务逻辑
func (l *department) SetDepartmentUsers(ctx context.Context, req *domain.SetDepartmentUser) (err error) {
	_, err = l.svcCtx.DepartmentModel.FindOne(ctx, req.DepId) // 验证部门是否存在
	if err != nil {
		return err
	}

	err = l.svcCtx.DepartmentUserModel.DeleteByDepId(ctx, req.DepId) // 先删除该部门的所有用户关联
	if err != nil {
		return err
	}

	return l.svcCtx.DepartmentUserModel.Inserts(ctx, req.DepId, req.UserIds) // 批量插入新的用户关联
}

// DepartmentUserInfo 获取用户部门信息业务逻辑（包含完整的上级部门层级）
func (l *department) DepartmentUserInfo(ctx context.Context, req *domain.IdPathReq) (resp *domain.Department, err error) {
	// 根据用户ID查找用户所属的部门关联
	depUser, err := l.svcCtx.DepartmentUserModel.FindByUserId(ctx, req.Id)
	if err != nil {
		return nil, errors.New("用户未关联任何部门")
	}

	// 根据部门ID查找部门信息
	dep, err := l.svcCtx.DepartmentModel.FindOne(ctx, depUser.DepId)
	if err != nil {
		return nil, errors.New("用户关联的部门不存在")
	}

	// 如果是根部门，直接返回
	if len(dep.ParentPath) == 0 {
		return dep.ToDepartment(), nil
	}

	// 解析父路径，获取所有上级部门ID
	parentIds := model.ParseParentPath(dep.ParentPath)
	pdeps, err := l.svcCtx.DepartmentModel.ListToMap(ctx, &domain.DepartmentListReq{
		DepIds: parentIds,
	})
	if err != nil {
		return nil, err
	}

	// 构建完整的部门层级结构
	var root *domain.Department
	var node *domain.Department
	for _, id := range parentIds {
		if _, ok := pdeps[id]; !ok {
			continue
		}

		if root == nil {
			// 第一个父部门作为根节点
			root = pdeps[id].ToDepartment()
			node = root
			continue
		}
		// 构建层级关系
		tmp := pdeps[id].ToDepartment()
		node.Child = append(node.Child, tmp)
		node = tmp
	}

	// 将用户直接关联的部门添加为最后一级
	if node != nil {
		node.Child = append(node.Child, dep.ToDepartment())
	}

	return root, nil
}
