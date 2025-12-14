package trainings

import (
 "errors"
 "fmt"
 "strconv"
 "strings"
 "time"

 "github.com/Yandex-Practicum/tracker/internal/personaldata"
 "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
 Steps        int
 TrainingType string
 Duration     time.Duration
 personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
    parts := strings.Split(datastring, ",")
    
    if len(parts) != 3 {
        return errors.New("неверный формат данных")
    }

    // Парсим шаги
    steps, err := strconv.Atoi(parts[0])
    if err != nil {
        return err
    }

    // Проверяем шаги ДО присваивания
    if steps <= 0 {
        return errors.New("количество шагов должно быть больше нуля")
    }
    t.Steps = steps // Присваиваем значение только после успешной проверки

    t.TrainingType = parts[1]

    // Парсим продолжительность
    duration, err := time.ParseDuration(parts[2])
    if err != nil {
        return err
    }

    // Проверяем продолжительность ДО присваивания
    if duration <= 0 {
        return errors.New("продолжительность тренировки должна быть больше нуля")
    }
    t.Duration = duration // Присваиваем значение только после успешной проверки

    return nil
}



func (t Training) ActionInfo() (string, error) {
 distance := spentenergy.Distance(t.Steps, t.Height)
 meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
 
 var calories float64
 var err error
 
 switch t.TrainingType {
 case "Бег":
  calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
  if err != nil {
   return "", err
  }
 case "Ходьба":
  calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
  if err != nil {
   return "", err
  }
 default:
  return "", errors.New("неизвестный тип тренировки")
 }
 
 result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
 result += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours())
 result += fmt.Sprintf("Дистанция: %.2f км.\n", distance)
 result += fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed)
 result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)
 
 return result, nil
}

