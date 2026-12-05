// PTSceneDelegate - the window with the root (PTRoot), and the app's coming and going: in front the
// state refreshes and retries (PTState.active), the install queue goes on (PTInstaller); going to the
// background asks iOS for the next background refresh (PTBackground).
#import <UIKit/UIKit.h>

@interface PTSceneDelegate : UIResponder <UIWindowSceneDelegate>
@property (nonatomic, strong) UIWindow *window;
@end
