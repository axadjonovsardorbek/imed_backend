package models

// SearchReq mobil qidiruv so'rovi (TZ 2.1, 2-bosqich).
type SearchReq struct {
	Query    string
	Limit    int
	Language string
	UserId   string
	// PublicOnly faqat bepul kurslar (review akkaunti).
	PublicOnly bool
}

type SearchSubject struct {
	Id       string  `json:"id"`
	Name     *string `json:"name"`
	ImageUrl *string `json:"image_url"`
}

type SearchCourse struct {
	Id          string  `json:"id"`
	Name        *string `json:"name"`
	ImageUrl    *string `json:"image_url"`
	SubjectId   *string `json:"subject_id"`
	SubjectName *string `json:"subject_name"`
}

type SearchLesson struct {
	Id          string  `json:"id"`
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	IsPublic    bool    `json:"is_public"`
	CourseId    *string `json:"course_id"`
	CourseName  *string `json:"course_name"`
	SubjectName *string `json:"subject_name"`
}

type SearchTest struct {
	Id         string  `json:"id"`
	Title      *string `json:"title"`
	LessonId   string  `json:"lesson_id"`
	LessonName *string `json:"lesson_name"`
	CourseName *string `json:"course_name"`
}

type SearchRes struct {
	Query    string          `json:"query"`
	Subjects []SearchSubject `json:"subjects"`
	Courses  []SearchCourse  `json:"courses"`
	Lessons  []SearchLesson  `json:"lessons"`
	Tests    []SearchTest    `json:"tests"`
}
