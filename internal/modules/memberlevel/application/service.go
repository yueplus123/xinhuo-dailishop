package application

import (
	"github.com/shopspring/decimal"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	memberlevelcontract "github.com/dujiao-next/internal/modules/memberlevel/contract"
	memberleveldomain "github.com/dujiao-next/internal/modules/memberlevel/domain"
)

// Service 会员等级服务
type Service struct {
	levelRepo     memberlevelcontract.LevelRepository
	priceRepo     memberlevelcontract.PriceRepository
	userRepo      memberlevelcontract.UserRepository
	userPriceRepo memberlevelcontract.UserPriceRepository
}

// NewService 创建会员等级服务
func NewService(
	levelRepo memberlevelcontract.LevelRepository,
	priceRepo memberlevelcontract.PriceRepository,
	userRepo memberlevelcontract.UserRepository,
	userPriceRepo memberlevelcontract.UserPriceRepository,
) *Service {
	return &Service{
		levelRepo:     levelRepo,
		priceRepo:     priceRepo,
		userRepo:      userRepo,
		userPriceRepo: userPriceRepo,
	}
}

// --- 等级 CRUD ---

func (s *Service) GetByID(id uint) (*memberleveldomain.MemberLevel, error) {
	return s.levelRepo.GetByID(id)
}

func (s *Service) ListLevels(filter memberlevelcontract.ListFilter) ([]memberleveldomain.MemberLevel, int64, error) {
	return s.levelRepo.List(filter)
}

func (s *Service) ListActiveLevels() ([]memberleveldomain.MemberLevel, error) {
	return s.levelRepo.ListAllActive()
}

func (s *Service) CreateLevel(level *memberleveldomain.MemberLevel) error {
	existing, err := s.levelRepo.GetBySlug(level.Slug)
	if err != nil {
		return err
	}
	if existing != nil {
		return memberlevelcontract.ErrSlugExists
	}
	if err := s.ensureActiveSortOrderAvailable(level); err != nil {
		return err
	}
	if level.IsDefault {
		if err := s.levelRepo.ClearDefault(0); err != nil {
			return err
		}
	}
	return s.levelRepo.Create(level)
}

func (s *Service) UpdateLevel(level *memberleveldomain.MemberLevel) error {
	existing, err := s.levelRepo.GetBySlug(level.Slug)
	if err != nil {
		return err
	}
	if existing != nil && existing.ID != level.ID {
		return memberlevelcontract.ErrSlugExists
	}
	if err := s.ensureActiveSortOrderAvailable(level); err != nil {
		return err
	}
	if level.IsDefault {
		if err := s.levelRepo.ClearDefault(level.ID); err != nil {
			return err
		}
	}
	return s.levelRepo.Update(level)
}

func (s *Service) ensureActiveSortOrderAvailable(level *memberleveldomain.MemberLevel) error {
	if level == nil || !level.IsActive {
		return nil
	}
	existing, err := s.levelRepo.GetActiveBySortOrder(level.SortOrder, level.ID)
	if err != nil {
		return err
	}
	if existing != nil {
		return memberlevelcontract.ErrSortOrderUsed
	}
	return nil
}

func (s *Service) DeleteLevel(id uint) error {
	level, err := s.levelRepo.GetByID(id)
	if err != nil {
		return err
	}
	if level == nil {
		return memberlevelcontract.ErrNotFound
	}
	if level.IsDefault {
		return memberlevelcontract.ErrDeleteDefault
	}
	return s.levelRepo.Delete(id)
}

// --- 等级价 CRUD ---

func (s *Service) GetLevelPricesByProduct(productID uint) ([]memberleveldomain.MemberLevelPrice, error) {
	return s.priceRepo.ListByProduct(productID)
}

func (s *Service) BatchUpsertLevelPrices(prices []memberleveldomain.MemberLevelPrice) error {
	return s.priceRepo.BatchUpsert(prices)
}

func (s *Service) DeleteLevelPrice(id uint) error {
	return s.priceRepo.Delete(id)
}

// --- 价格解析 ---

// ResolveMemberPrice 会员等级模式已取消，直接返回原价、0 优惠。
func (s *Service) ResolveMemberPrice(levelID, productID, skuID uint, basePrice decimal.Decimal) (memberPrice decimal.Decimal, memberDiscount decimal.Decimal) {
	return basePrice, decimal.Zero
}

// ResolveCatalogPrice 解析目录展示价：会员等级模式已取消，仅按用户专属价解析。
// 无论专属价高于还是低于基础价，只要命中即按专属价展示。
func (s *Service) ResolveCatalogPrice(
	book UserPriceBook, levelID, productID, skuID uint,
	base decimal.Decimal,
) (price decimal.Decimal, hit bool, exclusive bool) {
	if userPrice, ok := book.Resolve(productID, skuID, base); ok {
		return userPrice, true, true
	}
	return base, false, false
}

// ResolveMemberPriceForProducts 批量解析会员价（用于商品列表）
func (s *Service) ResolveMemberPriceForProducts(levelID uint, productIDs []uint) (map[uint][]memberleveldomain.MemberLevelPrice, error) {
	if levelID == 0 || len(productIDs) == 0 {
		return nil, nil
	}
	// 检查会员等级是否启用
	level, err := s.levelRepo.GetByID(levelID)
	if err != nil || level == nil || !level.IsActive {
		return nil, nil
	}
	prices, err := s.priceRepo.ListByLevelAndProducts(levelID, productIDs)
	if err != nil {
		return nil, err
	}
	result := make(map[uint][]memberleveldomain.MemberLevelPrice)
	for _, p := range prices {
		result[p.ProductID] = append(result[p.ProductID], p)
	}
	return result, nil
}

// --- 等级升级 ---

// CheckAndUpgrade 会员等级模式已取消，不执行自动升级。
func (s *Service) CheckAndUpgrade(userID uint) error {
	return nil
}

// CheckAndDowngrade 会员等级模式已取消，不执行自动降级。
func (s *Service) CheckAndDowngrade(userID uint, qualifiedLevel *memberleveldomain.MemberLevel) error {
	return nil
}

// qualifiedRefundLevel 在退款事务内锁定用户，仅返回退款前已满足门槛的启用等级快照。
// 未达标、零门槛、无等级及已删除或禁用的等级均不由退款触发降级。
func (s *Service) qualifiedRefundLevel(userID uint) (*memberleveldomain.MemberLevel, error) {
	user, err := s.userRepo.GetByIDForUpdate(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, memberlevelcontract.ErrUserNotFound
	}
	if user.MemberLevelID == 0 {
		return nil, nil
	}
	level, err := s.levelRepo.GetByID(user.MemberLevelID)
	if err != nil {
		return nil, err
	}
	if level == nil || !level.IsActive || !s.meetsThreshold(user, level) {
		return nil, nil
	}
	return level, nil
}

func (s *Service) findUpgradeTarget(user *userdomain.User, levels []memberleveldomain.MemberLevel) (*memberleveldomain.MemberLevel, error) {
	if user == nil {
		return nil, nil
	}
	currentSortOrder, ok, err := s.resolveCurrentSortOrder(user.MemberLevelID, levels)
	if err != nil || !ok {
		return nil, err
	}
	for i := range levels {
		level := &levels[i]
		if level.ID == user.MemberLevelID {
			continue
		}
		if level.SortOrder <= currentSortOrder {
			continue
		}
		if s.meetsThreshold(user, level) {
			return level, nil
		}
	}
	return nil, nil
}

func (s *Service) resolveCurrentSortOrder(levelID uint, activeLevels []memberleveldomain.MemberLevel) (int, bool, error) {
	if levelID == 0 {
		return -1 << 60, true, nil
	}
	for _, level := range activeLevels {
		if level.ID == levelID {
			return level.SortOrder, true, nil
		}
	}
	level, err := s.levelRepo.GetByID(levelID)
	if err != nil || level == nil {
		return 0, false, err
	}
	return level.SortOrder, true, nil
}

// meetsThreshold 判断用户是否满足等级阈值（充值累计 OR 消费累计）
func (s *Service) meetsThreshold(user *userdomain.User, level *memberleveldomain.MemberLevel) bool {
	rechargeThreshold := level.RechargeThreshold.Decimal
	spendThreshold := level.SpendThreshold.Decimal

	if rechargeThreshold.GreaterThan(decimal.Zero) &&
		user.TotalRecharged.Decimal.GreaterThanOrEqual(rechargeThreshold) {
		return true
	}
	if spendThreshold.GreaterThan(decimal.Zero) &&
		user.TotalSpent.Decimal.GreaterThanOrEqual(spendThreshold) {
		return true
	}
	return false
}

// OnRechargeCompleted 充值到账后触发
func (s *Service) OnRechargeCompleted(userID uint, amount decimal.Decimal) error {
	if userID == 0 {
		return nil
	}
	if err := s.userRepo.IncrementTotalRecharged(userID, amount); err != nil {
		return err
	}
	return s.CheckAndUpgrade(userID)
}

// OnRechargeRefunded 扣回本次退款对应的累计充值，仅对本次退款导致失去资格的等级执行回退。
// 调用方须将仓储绑定到退款事务，保证扣款、退款记录与累计充值同步提交。
func (s *Service) OnRechargeRefunded(userID uint, amount decimal.Decimal) error {
	if userID == 0 || !amount.Round(2).IsPositive() {
		return nil
	}
	level, err := s.qualifiedRefundLevel(userID)
	if err != nil {
		return err
	}
	if err := s.userRepo.DecrementTotalRecharged(userID, amount); err != nil {
		return err
	}
	return s.CheckAndDowngrade(userID, level)
}

// OnOrderPaid 订单支付成功后触发
func (s *Service) OnOrderPaid(userID uint, amount decimal.Decimal) error {
	if userID == 0 {
		return nil
	}
	if err := s.userRepo.IncrementTotalSpent(userID, amount); err != nil {
		return err
	}
	return s.CheckAndUpgrade(userID)
}

// OnOrderRefunded 扣回本次订单退款对应的累计消费，仅对本次退款导致失去资格的等级执行回退。
// 调用方须将仓储绑定到订单退款事务。
func (s *Service) OnOrderRefunded(userID uint, amount decimal.Decimal) error {
	if userID == 0 || !amount.Round(2).IsPositive() {
		return nil
	}
	level, err := s.qualifiedRefundLevel(userID)
	if err != nil {
		return err
	}
	if err := s.userRepo.DecrementTotalSpent(userID, amount); err != nil {
		return err
	}
	return s.CheckAndDowngrade(userID, level)
}

// AssignDefaultLevel 会员等级模式已取消，不再为新用户分配默认等级。
func (s *Service) AssignDefaultLevel(userID uint) error {
	return nil
}

// SetUserLevel 管理员手动设置用户等级
func (s *Service) SetUserLevel(userID, levelID uint) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return memberlevelcontract.ErrUserNotFound
	}
	if levelID > 0 {
		level, err := s.levelRepo.GetByID(levelID)
		if err != nil {
			return err
		}
		if level == nil {
			return memberlevelcontract.ErrNotFound
		}
	}
	user.MemberLevelID = levelID
	return s.userRepo.Update(user)
}

// BackfillDefaultLevel 为所有未分配等级的老用户批量分配默认等级，返回影响行数
func (s *Service) BackfillDefaultLevel() (int64, error) {
	defaultLevel, err := s.levelRepo.GetDefault()
	if err != nil {
		return 0, err
	}
	if defaultLevel == nil {
		return 0, memberlevelcontract.ErrNotFound
	}
	return s.userRepo.AssignDefaultMemberLevel(defaultLevel.ID)
}
