/*
Copyright paskal.maksim@gmail.com
Licensed under the Apache License, Version 2.0 (the "License")
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package internal

import (
	"context"
	"encoding/json"
	"os"

	"github.com/maksim-paskal/k8s-supervisord/pkg/manager"
	"github.com/maksim-paskal/k8s-supervisord/pkg/web"

	"github.com/pkg/errors"
	"go.yaml.in/yaml/v3"
)

func NewApplication() *Application {
	return &Application{
		Web: web.NewInstance(),
	}
}

type Application struct {
	Web     *web.Instance
	Threads []*manager.Thread
}

func (app *Application) LoadYamlConfig(ctx context.Context, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrap(err, "failed to read YAML config file")
	}

	if err := yaml.Unmarshal(raw, app); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML config")
	}

	return nil
}

func (app *Application) String() string {
	a, _ := json.Marshal(app)

	return string(a)
}

func (app *Application) Init(defaltThread *manager.Thread) error {
	if len(app.Threads) == 0 {
		return errors.New("no threads to initialize")
	}

	for _, thread := range app.Threads {
		thread.MergeDefaults(defaltThread)
	}

	for _, thread := range app.Threads {
		if err := thread.Validate(); err != nil {
			return errors.Wrapf(err, "failed to validate thread %s", thread.Name)
		}
	}

	app.Web.SetThreads(app.Threads)

	return nil
}

func (app *Application) Run(ctx context.Context) {
	go app.Web.Start(ctx)

	for _, thread := range app.Threads {
		go thread.Run(ctx)
	}
}
