package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"

	"texting-dojo/internal/config"
	"texting-dojo/internal/security"
)

type CourseOverviewView struct {
	Title    string
	Content  string
	User     *core.Record
	Courses  []CourseCard
	Enrolled []EnrolledCourseCard
}

type CourseCard struct {
	Id          string
	Title       string
	Slug        string
	Description string
	PriceCents  int64
}

type EnrolledCourseCard struct {
	Title   string
	Slug    string
	Status  string
	Modules int
}

type LessonPageView struct {
	Title      string
	Content    string
	User       *core.Record
	Course     CourseCard
	Lesson     LessonView
	EmbedURL   string
	ScenarioID string
	ModuleList []LessonLink
}

type LessonView struct {
	Id          string
	Title       string
	Summary     string
	Order       int
	ScenarioSet bool
}

type LessonLink struct {
	Title     string
	Slug      string
	Active    bool
	Available bool
}

const bunnyTokenLifetime = 2 * time.Hour

// signedBunnyEmbedURL returns a short-lived signed player URL. When Bunny
// credentials are not configured it returns an empty string so the template
// can show a setup notice instead of a broken iframe.
func signedBunnyEmbedURL(bunny config.BunnyConfig, videoID string, expiresUnix int64) string {
	if bunny.LibraryID == "" || bunny.TokenKey == "" || videoID == "" {
		return ""
	}
	base := bunny.EmbedBaseURL
	if base == "" {
		base = "https://iframe.mediadelivery.net"
	}
	token := security.GenerateBunnyToken(bunny.TokenKey, videoID, expiresUnix)
	return fmt.Sprintf(
		"%s/embed/%s/%s?token=%s&expires=%d",
		strings.TrimRight(base, "/"),
		bunny.LibraryID,
		videoID,
		token,
		expiresUnix,
	)
}

func courseOverviewHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, err := RequireAuth(e, app)
		if err != nil {
			return err
		}

		enrollments, err := app.FindRecordsByFilter(
			"user_enrollments",
			"user = {:userId} && status = 'active'",
			"-enrolled_at",
			50, 0,
			map[string]any{"userId": user.Id},
		)
		if err != nil {
			app.Logger().Error("Failed to load enrollments for course overview", "error", err)
		}

		var enrolled []EnrolledCourseCard
		for _, enrollment := range enrollments {
			course, err := app.FindRecordById("courses", enrollment.GetString("course"))
			if err != nil {
				continue
			}
			modules, _ := app.FindRecordsByFilter(
				"modules",
				"course = {:courseId}",
				"order",
				50, 0,
				map[string]any{"courseId": course.Id},
			)
			moduleCount := len(modules)
			for _, module := range modules {
				lessons, _ := app.FindRecordsByFilter("lessons", "module = {:moduleId}", "order", 0, 0, map[string]any{"moduleId": module.Id})
				moduleCount += len(lessons)
			}
			enrolled = append(enrolled, EnrolledCourseCard{
				Title:   course.GetString("title"),
				Slug:    course.GetString("slug"),
				Status:  enrollment.GetString("status"),
				Modules: moduleCount,
			})
		}

		return RenderPage(e, "course.html", &CourseOverviewView{
			Title:    "My Courses",
			Content:  "course",
			User:     user,
			Enrolled: enrolled,
		})
	}
}

// requireActiveEnrollment returns the course record if the user holds an
// active enrollment; ok=false means redirect to the sales page.
func requireActiveEnrollment(app core.App, userId, courseSlug string) (*core.Record, bool) {
	course, err := app.FindFirstRecordByFilter(
		"courses",
		"slug = {:slug}",
		map[string]any{"slug": courseSlug},
	)
	if err != nil {
		return nil, false
	}
	if _, err := app.FindFirstRecordByFilter(
		"user_enrollments",
		"user = {:userId} && course = {:courseId} && status = 'active'",
		map[string]any{"userId": userId, "courseId": course.Id},
	); err != nil {
		return nil, false
	}
	return course, true
}

// courseOpenHandler redirects an enrolled user to the first lesson of the
// requested course (GET /course/{course_slug}).
func courseOpenHandler(app core.App, cfg config.Config) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, authErr := RequireAuth(e, app)
		if authErr != nil {
			return authErr
		}
		courseSlug := e.Request.PathValue("course_slug")

		course, ok := requireActiveEnrollment(app, user.Id, courseSlug)
		if !ok {
			return e.Redirect(http.StatusSeeOther, "/course/dating")
		}

		modules, err := app.FindRecordsByFilter("modules", "course = {:courseId}", "order", 1, 0, map[string]any{"courseId": course.Id})
		if err != nil || len(modules) == 0 {
			return renderErrorPage(e, app, "Course Empty", "This course has no modules yet.", "/course", "Back to My Courses")
		}
		lessons, err := app.FindRecordsByFilter("lessons", "module = {:moduleId}", "order", 1, 0, map[string]any{"moduleId": modules[0].Id})
		if err != nil || len(lessons) == 0 {
			return renderErrorPage(e, app, "Course Empty", "This course has no lessons yet.", "/course", "Back to My Courses")
		}
		return e.Redirect(http.StatusSeeOther, "/course/"+courseSlug+"/"+lessons[0].GetString("slug"))
	}
}

func lessonPageHandler(app core.App, cfg config.Config) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		user, authErr := RequireAuth(e, app)
		if authErr != nil {
			return authErr
		}

		courseSlug := e.Request.PathValue("course_slug")
		lessonSlug := e.Request.PathValue("lesson_slug")

		course, ok := requireActiveEnrollment(app, user.Id, courseSlug)
		if !ok {
			return e.Redirect(http.StatusSeeOther, "/course/dating")
		}

		lesson, err := app.FindFirstRecordByFilter(
			"lessons",
			"slug = {:lessonSlug} && module.course = {:courseId}",
			map[string]any{"lessonSlug": lessonSlug, "courseId": course.Id},
		)
		if err != nil {
			app.Logger().Warn("Lesson not found", "courseSlug", courseSlug, "lessonSlug", lessonSlug)
			return renderErrorPage(e, app, "Lesson Not Found", "This lesson doesn't exist or is not part of this course.", "/course", "Back to My Courses")
		}

		expires := time.Now().Add(bunnyTokenLifetime).Unix()
		embedURL := signedBunnyEmbedURL(cfg.Bunny, lesson.GetString("bunny_video_id"), expires)

		scenarioID := lesson.GetString("scenario")

		return RenderPage(e, "lesson.html", &LessonPageView{
			Title:      lesson.GetString("title"),
			Content:    "lesson",
			User:       user,
			Course:     CourseCard{Title: course.GetString("title"), Slug: course.GetString("slug")},
			Lesson:     LessonView{Id: lesson.Id, Title: lesson.GetString("title"), Summary: lesson.GetString("summary_md"), Order: int(lesson.GetInt("order")), ScenarioSet: scenarioID != ""},
			EmbedURL:   embedURL,
			ScenarioID: scenarioID,
		})
	}
}
