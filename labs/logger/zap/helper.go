package zap

import "go.uber.org/zap"

//GetNamedLogger 避免name嵌套
func GetNamedLogger(root *zap.Logger, module string) *zap.Logger {
    if root.Name() != "" {
        root.DPanic("GetNamedLogger base logger must be root unnamed logger",
            zap.String("current_name", root.Name()),
            zap.String("want_module", module))
        return root
    }
    return root.Named(module)
}
