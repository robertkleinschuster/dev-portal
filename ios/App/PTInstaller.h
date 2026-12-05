// PTInstaller - installing through the portal. An install opens the app's https install page
// (<page>/install, docs/api.md): Safari comes to the front, follows the 302 to iOS's installer and asks.
// Opened as x-safari-https:// (DPSafariURL) so it is Safari whatever the default browser - Firefox or
// Chrome don't hand the redirect to iOS's installer; then the plain https page, then the itms-services
// link, each only when the one before couldn't be opened (DPOpenInOrder).
// Never the itms-services link first: opened from inside a foreground app, iOS leaves the install
// "pending" for as long as that app stays in front (measured on an iPhone, 2026-12).
//
// "Alle aktualisieren" is a queue: iOS asks for every app on its own and takes the viewer to Safari each
// time, so one install is opened at a time and the next when the Portal comes back to the front. The
// Portal itself goes last (installing it ends the app). Main thread.
#import <UIKit/UIKit.h>
#import "PTCatalog.h"

NS_ASSUME_NONNULL_BEGIN

extern NSString *const PTInstallerChanged;

@interface PTInstaller : NSObject
+ (instancetype)shared;
// the current build of `app`
- (void)install:(PTApp *)app;
// a release's install (the Portal's own update notice)
- (void)installRelease:(DPRelease *)release;
// its previous build (a rollback): <page>/builds/<build>/install, or the build's itms-services link from
// a portal without that page
- (void)installPrevious:(PTApp *)app;
// every app of `apps`, one after another (the Portal itself last)
- (void)installAll:(NSArray *)apps;
- (void)cancelAll;

@property (nonatomic, readonly) BOOL queueRunning;
@property (nonatomic, readonly) NSUInteger queueTotal, queueStarted;   // apps in the run, opened so far
@property (nonatomic, readonly, copy, nullable) NSString *queueCurrent; // the app last opened
@property (nonatomic, readonly, copy, nullable) NSString *queueNext;    // the app opened next

// the scene came to the front: the queue opens its next install
- (void)becameActive;
@end

NS_ASSUME_NONNULL_END
