#import "PTSceneDelegate.h"
#import "PTRoot.h"
#import "PTState.h"
#import "PTInstaller.h"
#import "PTBackground.h"
#import "PTNotifications.h"

@implementation PTSceneDelegate

- (void)scene:(UIScene *)scene willConnectToSession:(UISceneSession *)session options:(UISceneConnectionOptions *)options {
    if (![scene isKindOfClass:UIWindowScene.class]) return;
    self.window = [[UIWindow alloc] initWithWindowScene:(UIWindowScene *)scene];
    PTRoot *root = [PTRoot new];
    self.window.rootViewController = root;
    [self.window makeKeyAndVisible];
    [root applyLaunchArguments];
}

- (void)sceneDidBecomeActive:(UIScene *)scene {
    PTState *s = PTState.shared;
    s.active = YES;
    [s refresh];
    [PTNotifications.shared refresh];   // the viewer may have changed it in Settings
    [PTInstaller.shared becameActive];
}

- (void)sceneWillResignActive:(UIScene *)scene {
    PTState.shared.active = NO;
}

- (void)sceneDidEnterBackground:(UIScene *)scene {
    [PTBackground.shared schedule];
}

@end
