package models

// ===== Admin =====

type TestOptionBody struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type TestQuestionBody struct {
	Text     string `json:"text"`
	ImageUrl string `json:"image_url"`
	// Explanation javob berilgach to'g'ri javob bilan ko'rsatiladigan izoh (ixtiyoriy).
	Explanation string           `json:"explanation"`
	OrderNum    int              `json:"order_num"`
	Options     []TestOptionBody `json:"options"`
}

type TestCreateBody struct {
	LessonId     string             `json:"lesson_id"`
	Title        map[string]string  `json:"title"`
	TimeLimitSec *int               `json:"time_limit_sec"`
	OrderNum     int                `json:"order_num"`
	Questions    []TestQuestionBody `json:"questions"`
}

type TestCreateReq struct {
	LessonId     string
	Title        string
	TimeLimitSec *int
	OrderNum     int
	Questions    []TestQuestionBody
}

type TestUpdateBody struct {
	Title        map[string]string `json:"title"`
	TimeLimitSec *int              `json:"time_limit_sec"`
	OrderNum     int               `json:"order_num"`
}

type TestUpdateReq struct {
	Id           string
	Title        string
	TimeLimitSec *int
	OrderNum     int
}

type TestQuestionReq struct {
	Id     string // question id (update)
	TestId string // test id (create)
	TestQuestionBody
}

type TestOptionRes struct {
	Id        string `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
	OrderNum  int    `json:"order_num"`
}

type TestQuestionRes struct {
	Id          string          `json:"id"`
	Text        string          `json:"text"`
	ImageUrl    *string         `json:"image_url"`
	Explanation *string         `json:"explanation"`
	OrderNum int             `json:"order_num"`
	Options  []TestOptionRes `json:"options"`
}

type TestRes struct {
	Id            string            `json:"id"`
	LessonId      string            `json:"lesson_id"`
	Title         map[string]string `json:"title"`
	TimeLimitSec  *int              `json:"time_limit_sec"`
	OrderNum      int               `json:"order_num"`
	QuestionCount int               `json:"question_count"`
	Questions     []TestQuestionRes `json:"questions,omitempty"`
	CreatedAt     string            `json:"created_at"`
	UpdatedAt     string            `json:"updated_at"`
}

type TestGetListReq struct {
	LessonId string
	Filter   Pagination
}

type TestList struct {
	Tests []TestRes `json:"tests"`
	Count int       `json:"count"`
}

type TestImportRes struct {
	Imported int `json:"imported"`
}

// ===== Mobile =====

type TestOptionMobile struct {
	Id   string `json:"id"`
	Text string `json:"text"`
}

type TestQuestionMobile struct {
	Id       string             `json:"id"`
	Text     string             `json:"text"`
	ImageUrl *string            `json:"image_url"`
	Options  []TestOptionMobile `json:"options"`
}

type TestMobileRes struct {
	Id           string               `json:"id"`
	LessonId     string               `json:"lesson_id"`
	Title        string               `json:"title"`
	TimeLimitSec *int                 `json:"time_limit_sec"`
	Questions    []TestQuestionMobile `json:"questions"`
	BestPercent  *float64             `json:"best_percent"`
	// QuestionCount va LastPercent test kartochkasi uchun: savollar soni, oxirgi yakunlangan urinish natijasi.
	QuestionCount int      `json:"question_count"`
	LastPercent   *float64 `json:"last_percent"`
}

type TestShortMobile struct {
	Id            string   `json:"id"`
	Title         string   `json:"title"`
	TimeLimitSec  *int     `json:"time_limit_sec"`
	QuestionCount int      `json:"question_count"`
	BestPercent   *float64 `json:"best_percent"`
	LastPercent   *float64 `json:"last_percent"`
}

type TestStartRes struct {
	AttemptId    string `json:"attempt_id"`
	StartedAt    string `json:"started_at"`
	TimeLimitSec *int   `json:"time_limit_sec"`
}

type TestAnswerBody struct {
	QuestionId string `json:"question_id"`
	OptionId   string `json:"option_id"`
}

type TestAnswerReq struct {
	AttemptId  string
	UserId     string
	QuestionId string
	OptionId   string
}

type TestAnswerRes struct {
	IsCorrect       bool    `json:"is_correct"`
	CorrectOptionId string  `json:"correct_option_id"`
	Explanation     *string `json:"explanation"`
}

type TestAttemptReq struct {
	AttemptId string
	UserId    string
}

type TestFinishRes struct {
	AttemptId    string  `json:"attempt_id"`
	TestId       string  `json:"test_id"`
	CorrectCount int     `json:"correct_count"`
	TotalCount   int     `json:"total_count"`
	Percent      float64 `json:"percent"`
	NextLessonId *string `json:"next_lesson_id"`
}

type TestHistoryReq struct {
	UserId   string
	Language string
	Filter   Pagination
}

// TestHistoryItem bitta test bo'yicha foydalanuvchining barcha urinishlari jamlanmasi (T-15).
type TestHistoryItem struct {
	TestId         string  `json:"test_id"`
	TestTitle      string  `json:"test_title"`
	LessonId       string  `json:"lesson_id"`
	CourseId       string  `json:"course_id"`
	CourseName     string  `json:"course_name"`
	BestPercent    float64 `json:"best_percent"`
	Attempts       int     `json:"attempts"`
	LastAttemptId  string  `json:"last_attempt_id"`
	LastFinishedAt string  `json:"last_finished_at"`
}

type TestHistorySummary struct {
	TestsCount     int     `json:"tests_count"`
	AveragePercent float64 `json:"average_percent"`
	BestPercent    float64 `json:"best_percent"`
}

type TestHistoryRes struct {
	Summary TestHistorySummary `json:"summary"`
	PaginationResponse
}

type TestListMobileReq struct {
	UserId         string
	Language       string
	CourseId       string
	SubjectId      string
	OnlyUnfinished bool
	PublicOnly     bool
	Filter         Pagination
}

// TestListItemMobile Testlar tabidagi bitta qator. Maydonlar dars javobidagi quizzes[] bilan mos.
type TestListItemMobile struct {
	Id            string   `json:"id"`
	Title         string   `json:"title"`
	LessonId      string   `json:"lesson_id"`
	LessonName    string   `json:"lesson_name"`
	CourseId      string   `json:"course_id"`
	CourseName    string   `json:"course_name"`
	QuestionCount int      `json:"question_count"`
	TimeLimitSec  *int     `json:"time_limit_sec"`
	BestPercent   *float64 `json:"best_percent"`
	LastPercent   *float64 `json:"last_percent"`
	AttemptCount  int      `json:"attempt_count"`
	IsCompleted   bool     `json:"is_completed"`
}
