// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Re-export application projection contracts from runtime
// +----------------------------------------------------------------------
package projection

import appprojection "github.com/darkerjoe/liongo/ddd/application/projection"

// Projection is the application projection contract used by the runtime.
type Projection = appprojection.Projection

// Rebuilder is the application read-model rebuild capability used by the runtime.
type Rebuilder = appprojection.Rebuilder
