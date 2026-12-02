package models

import "time"

// 阶段 3:学员账号和学习进度。
//
// 学员(App / 小程序的用户)和后台管理员是两套账号:学员表在这里,登录令牌也单独签发
// (service/member.go),管理员的令牌在学员接口上无效,反过来也一样。
// 不登录也能学,进度先存在手机上;登录后合并到账号。

// WikiMember 学员。手机号只存哈希和打码后的样子(138****5678),不存明文。
type WikiMember struct {
	Id          int     `json:"id" gorm:"primaryKey;autoIncrement"`
	PhoneHash   *string `json:"-" gorm:"size:64;uniqueIndex;comment:手机号哈希(没绑手机为空)"`
	PhoneMask   string  `json:"phoneMask" gorm:"size:16;comment:打码手机号"`
	WeappOpenId *string `json:"-" gorm:"size:64;uniqueIndex;comment:小程序 openid(没绑为空)"`
	Nickname    string  `json:"nickname" gorm:"size:32"`
	Stage       string  `json:"stage" gorm:"size:16;comment:学段编码"`
	LastEntryId int     `json:"lastEntryId" gorm:"comment:最近在学的知识点"`
	LastName    string  `json:"lastName" gorm:"size:64;comment:最近在学的知识点名"`
	// 学习提醒:App 里的设置同步上来,以后推送任务(小程序订阅消息 / App 推送)按它发
	RemindOn    bool       `json:"remindOn"`
	RemindTime  string     `json:"remindTime" gorm:"size:8;comment:提醒时间 HH:MM"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (WikiMember) TableName() string { return "wiki_member" }

// WikiSmsCode 发出去的短信验证码。开发期是固定验证码,也照样记一条,用来限制发送频率。
type WikiSmsCode struct {
	Id        int    `gorm:"primaryKey;autoIncrement"`
	PhoneHash string `gorm:"size:64;index"`
	Code      string `gorm:"size:8"`
	Tries     int    `gorm:"comment:输错次数"`
	Used      bool   `gorm:"comment:已用过"`
	ExpireAt  time.Time
	CreatedAt time.Time
}

func (WikiSmsCode) TableName() string { return "wiki_sms_code" }

// WikiProgress 一个学员在一个知识点上的进度:学完没有、"看懂了吗"选的什么。
type WikiProgress struct {
	Id           int        `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberId     int        `json:"memberId" gorm:"uniqueIndex:idx_progress_member_entry"`
	EntryId      int        `json:"entryId" gorm:"uniqueIndex:idx_progress_member_entry"`
	LearnedAt    *time.Time `json:"learnedAt" gorm:"comment:学完时间(空=没学完)"`
	Feedback     string     `json:"feedback" gorm:"size:8;comment:got 看懂了 / not 没看懂"`
	FeedbackCard string     `json:"feedbackCard" gorm:"size:16;comment:看的是哪个学段的讲解卡"`
	FeedbackAt   *time.Time `json:"feedbackAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

func (WikiProgress) TableName() string { return "wiki_progress" }

// WikiQuizAttempt 作答记录。错题本 = 每道题最近一次作答是错的。
type WikiQuizAttempt struct {
	Id         int       `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberId   int       `json:"memberId" gorm:"index:idx_attempt_member_question"`
	QuestionId int       `json:"questionId" gorm:"index:idx_attempt_member_question"`
	EntryId    int       `json:"entryId"`
	Right      bool      `json:"right"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (WikiQuizAttempt) TableName() string { return "wiki_quiz_attempt" }

// WikiReview 间隔复习的进度:一个学员在一个知识点上复习到第几档、下次哪天复习。
// 档位和间隔天数由 App 算(app/src/utils/review.ts),这里只存结果;合并时以最近一次复习为准。
// 学完但从没复习过的知识点没有这一行(App 按学完时间推出第一次复习日期)。
type WikiReview struct {
	Id       int       `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberId int       `json:"memberId" gorm:"uniqueIndex:idx_review_member_entry"`
	EntryId  int       `json:"entryId" gorm:"uniqueIndex:idx_review_member_entry"`
	Step     int       `json:"step" gorm:"comment:复习到第几档(到顶 = 已掌握)"`
	DueAt    time.Time `json:"dueAt" gorm:"comment:下次复习日期"`
	LastAt   time.Time `json:"lastAt" gorm:"comment:最近一次复习时间"`
}

func (WikiReview) TableName() string { return "wiki_review" }

// WikiAsk 问 AI 老师的一问一答。每天的提问次数按这张表数。
type WikiAsk struct {
	Id        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberId  int       `json:"memberId" gorm:"index"`
	EntryId   int       `json:"entryId"`
	Stage     string    `json:"stage" gorm:"size:16"`
	Intent    string    `json:"intent" gorm:"size:16;comment:example/simpler/quiz/空=自由提问"`
	Question  string    `json:"question" gorm:"type:text"`
	Answer    string    `json:"answer" gorm:"type:text"`
	Provider  string    `json:"provider" gorm:"size:32;comment:哪个模型答的(mock=开发期假回答)"`
	CreatedAt time.Time `json:"createdAt" gorm:"index"`
}

func (WikiAsk) TableName() string { return "wiki_ask" }
