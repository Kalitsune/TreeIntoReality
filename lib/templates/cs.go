package templates

import (
	"fmt"
	"github.com/Kalitsune/treeintoreality/types"
	"strings"
)

func CsTemplate(node *types.Node, prefix string) string {
	const res = "namespace %s;\n\npublic class %s\n{\n	\n}"

	path := strings.Replace(strings.Trim(prefix, "/"), "/", ".", -1)
  name := node.Name
  if strings.HasSuffic(name, ".cs") {
    name = name[:len(name)-3]
  }

	return fmt.Sprintf(res, path, name)
}
