package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const imported = `services:
  adguardhome:
    image: adguard/adguardhome:v0.107.52
    hostname: adguardhome
    environment:
      TZ: Europe/Paris
    ports:
      - "53:53/tcp"
    volumes:
      - adguard_work:/opt/adguardhome/work
    healthcheck:
      test: ["CMD-SHELL", "wget -q -O /dev/null http://127.0.0.1:3000/"]
      interval: 30s
    configs:
      - source: adguard_conf
        target: /opt/adguardhome/conf/AdGuardHome.yaml
    secrets:
      - source: adguard_password
secrets:
  adguard_password:
    file: ${SECRETS_DIR:?SECRETS_DIR is required}/adguard_password
configs:
  adguard_conf:
    content: |
      dns:
        port: 53
`

func TestImportReadsTheApp(t *testing.T) {
	spec, err := Import(imported, "")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Image != "adguard/adguardhome" || spec.Environment["TZ"] != "Europe/Paris" {
		t.Fatalf("spec = %+v", spec)
	}
	if len(spec.Configs) != 1 || spec.Configs[0].Source != "adguard_conf" || !strings.Contains(spec.Configs[0].Content, "port: 53") {
		t.Fatalf("configs = %+v", spec.Configs)
	}
	if len(spec.Secrets) != 1 || spec.Secrets[0].Type != "file" {
		t.Fatalf("secrets = %+v", spec.Secrets)
	}
	if spec.Healthcheck == nil || !strings.Contains(spec.Healthcheck.Test, "wget") {
		t.Fatalf("healthcheck = %+v", spec.Healthcheck)
	}
}

func TestImportConformsToTheStore(t *testing.T) {
	root := t.TempDir()
	store := NewStore(root)
	if _, err := store.Create(Spec{
		Image:       "adguard/adguardhome:v0.107.52",
		Environment: map[string]string{"OLD": "1"},
		Ports:       []string{"8080:80"},
	}); err != nil {
		t.Fatal(err)
	}
	spec, err := Import(imported, "")
	if err != nil {
		t.Fatal(err)
	}
	spec.Name = ImageName(spec.Image)
	if _, err := store.Update(spec.Name, spec); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(root, "services", "adguardhome", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "OLD") || strings.Contains(string(content), "8080:80") {
		t.Fatalf("extra fields survived:\n%s", content)
	}
	if !strings.Contains(string(content), "TZ: Europe/Paris") || !strings.Contains(string(content), "image: adguard/adguardhome:${ADGUARDHOME_TAG") {
		t.Fatalf("import missing:\n%s", content)
	}
}
