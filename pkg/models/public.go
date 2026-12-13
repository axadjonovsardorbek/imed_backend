package models

// Veb-sayt uchun ochiq katalog (TZ 2.1, 2-bosqich): token talab qilinmaydi.
// Pullik mavzularning kontenti berilmaydi, faqat nomi va is_public belgisi.

type PublicSubject struct {
	Id           string  `json:"id"`
	Name         *string `json:"name"`
	ImageUrl     *string `json:"image_url"`
	CoursesCount int     `json:"courses_count"`
}

type PublicCourse struct {
	Id               string  `json:"id"`
	Name             *string `json:"name"`
	Description      *string `json:"description"`
	ImageUrl         *string `json:"image_url"`
	TeacherName      *string `json:"teacher_name"`
	LessonsCount     int     `json:"lessons_count"`
	FreeLessonsCount int     `json:"free_lessons_count"`
}

type PublicSubjectRes struct {
	PublicSubject
	Courses []PublicCourse `json:"courses"`
}

type PublicLesson struct {
	Id       string  `json:"id"`
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	Duration int     `json:"duration"`
	IsPublic bool    `json:"is_public"`
}

type PublicModule struct {
	Id      string         `json:"id"`
	Name    *string        `json:"name"`
	Lessons []PublicLesson `json:"lessons"`
}

type PublicCourseRes struct {
	PublicCourse
	SubjectId   *string        `json:"subject_id"`
	SubjectName *string        `json:"subject_name"`
	Modules     []PublicModule `json:"modules"`
}
