package domain

type ArticleStatus string

const (
	ArticleStatusPublish ArticleStatus = "publish"
	ArticleStatusDraft   ArticleStatus = "draft"
	ArticleStatusThrash  ArticleStatus = "thrash"
)

func (status ArticleStatus) IsValid() bool {
	switch status {
	case ArticleStatusPublish, ArticleStatusDraft, ArticleStatusThrash:
		return true
	default:
		return false
	}
}
