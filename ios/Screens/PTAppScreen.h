// PTAppScreen - one app: its icon, version and button, what is new, which of the user's devices run which
// build, the details (published, size, devices, minimum iOS, profile), and the previous build to go back
// to. It follows PTState: a refresh updates it in place; an app no longer published says so.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTAppScreen : UITableViewController
- (instancetype)initWithBundle:(NSString *)bundle;
@end

NS_ASSUME_NONNULL_END
