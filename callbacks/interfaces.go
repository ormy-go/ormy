package callbacks

import "github.com/ormy-go/ormy"

type BeforeCreateInterface interface {
	BeforeCreate(*ormy.DB) error
}

type AfterCreateInterface interface {
	AfterCreate(*ormy.DB) error
}

type BeforeUpdateInterface interface {
	BeforeUpdate(*ormy.DB) error
}

type AfterUpdateInterface interface {
	AfterUpdate(*ormy.DB) error
}

type BeforeSaveInterface interface {
	BeforeSave(*ormy.DB) error
}

type AfterSaveInterface interface {
	AfterSave(*ormy.DB) error
}

type BeforeDeleteInterface interface {
	BeforeDelete(*ormy.DB) error
}

type AfterDeleteInterface interface {
	AfterDelete(*ormy.DB) error
}

type AfterFindInterface interface {
	AfterFind(*ormy.DB) error
}
